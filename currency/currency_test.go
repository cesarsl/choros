package currency_test

import (
	"math"
	"slices"
	"testing"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/currency"
)

func TestCurrencyLookups(t *testing.T) {
	brl, ok := currency.ByCode(currency.BRL)
	if !ok || brl.Numeric != "986" || brl.MinorUnits != 2 || brl.Symbol != "R$" {
		t.Fatalf("unexpected BRL: %+v, ok=%v", brl, ok)
	}
	deHist := currency.HistoricalByCountry(choros.DE)
	if !slices.ContainsFunc(deHist, func(e currency.HistoricalEntry) bool { return e.Code == "DEM" && e.To != "" }) {
		t.Fatalf("expected DEM in DE historical currencies: %+v", deHist)
	}
	brHist := currency.HistoricalByCountry(choros.BR)
	if !slices.ContainsFunc(brHist, func(e currency.HistoricalEntry) bool { return e.Code == "BRR" }) {
		t.Fatalf("expected BRR in BR historical currencies: %+v", brHist)
	}

	jpy, ok := currency.ByCode("JPY")
	if !ok || jpy.MinorUnits != 0 {
		t.Fatalf("unexpected JPY: %+v, ok=%v", jpy, ok)
	}

	bhd, ok := currency.ByCode("BHD")
	if !ok || bhd.MinorUnits != 3 {
		t.Fatalf("unexpected BHD: %+v, ok=%v", bhd, ok)
	}

	// Leading-zero numeric code (036 = AUD).
	aud, ok := currency.ByNumeric("036")
	if !ok || aud.Code != "AUD" {
		t.Fatalf("ByNumeric(036) = %+v, ok=%v", aud, ok)
	}

	if _, ok := currency.ByName("brazilian real"); !ok {
		t.Fatal("expected ByName(brazilian real) to succeed")
	}

	// Multi-currency country (Panama: PAB + USD).
	paCurs := currency.ByCountry("PA")
	if len(paCurs) < 2 {
		t.Fatalf("expected >=2 currencies for PA, got %d", len(paCurs))
	}

	eurCountries := currency.CountriesFor("EUR")
	if len(eurCountries) < 20 {
		t.Fatalf("expected >=20 EUR countries, got %d", len(eurCountries))
	}
	for query, want := range map[string]currency.Code{
		"Bolivar Soberano":  "VES",
		"Pa'anga":           "TOP",
		"Córdoba Oro":       "NIO",
		"Costa Rican Colón": "CRC",
	} {
		if cur, ok := currency.ByName(query); !ok || cur.Code != want {
			t.Errorf("ByName(%q) = (%s, %v), want %s", query, cur.Code, ok, want)
		}
	}
	if cur, ok := currency.ByCode("brl"); !ok || cur.Code != currency.BRL {
		t.Fatalf("ByCode(brl) = (%+v, %v)", cur, ok)
	}
	if !currency.IsValid(currency.BRL) || currency.IsValid("brl") || currency.IsValid("ZZZ") {
		t.Fatal("unexpected currency.IsValid behavior")
	}

	// FormatMinor tests.
	fmtTests := []struct {
		minor   int64
		code    currency.Code
		country choros.Alpha2
		want    string
	}{
		{123456, currency.USD, choros.US, "$1,234.56"},
		{123456, currency.BRL, choros.BR, "R$ 1.234,56"},
		{123456, currency.JPY, choros.JP, "¥123,456"},
		{123456, currency.EUR, choros.DE, "1.234,56 €"},
		{123456, currency.EUR, choros.IE, "€1,234.56"},
		{1234500, currency.BHD, choros.BH, "\u200f1,234.500 .د.ب"},
		{-1234, currency.USD, choros.US, "-$12.34"},
		{123456789, currency.INR, choros.IN, "₹12,34,567.89"},
		{12345678, currency.INR, choros.IN, "₹1,23,456.78"},
		{1234567, currency.INR, choros.IN, "₹12,345.67"},
		{-123456, currency.EUR, choros.NL, "€ -1.234,56"},
		{123456, currency.CHF, choros.US, "CHF 1,234.56"},
		{123456, currency.USD, choros.DE, "1.234,56 $"},
		{0, currency.USD, choros.US, "$0.00"},
		{5, currency.USD, choros.US, "$0.05"},
	}
	for _, tc := range fmtTests {
		got, ok := currency.FormatMinor(tc.minor, tc.code, tc.country)
		if !ok || got != tc.want {
			t.Errorf("FormatMinor(%d, %s, %s) = (%q, %v), want %q", tc.minor, tc.code, tc.country, got, ok, tc.want)
		}
	}
	if _, ok := currency.FormatMinor(100, "ZZZ", choros.US); ok {
		t.Fatal("expected unknown currency to fail")
	}
	if got, ok := currency.FormatMinor(math.MinInt64, currency.USD, choros.US); !ok || got == "" || got[0] != '-' {
		t.Fatalf("FormatMinor(MinInt64) = (%q, %v)", got, ok)
	}
	if got, ok := currency.FormatMinorWithSymbol(123456, currency.USD, choros.BR, "US$"); !ok || got != "US$ 1.234,56" {
		t.Fatalf("FormatMinorWithSymbol(USD, BR, US$) = (%q, %v)", got, ok)
	}
	if got, ok := currency.FormatMinorWithSymbol(123456, currency.USD, choros.US, ""); !ok || got != "$1,234.56" {
		t.Fatalf("FormatMinorWithSymbol empty fallback = (%q, %v)", got, ok)
	}
	if _, ok := currency.FormatMinorWithSymbol(100, "ZZZ", choros.US, "$"); ok {
		t.Fatal("expected unknown currency to fail FormatMinorWithSymbol")
	}
}

func BenchmarkCurrencyByCode(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := currency.ByCode("BRL"); !ok {
			b.Fatal("expected BRL")
		}
	}
}

func TestCatalogIsolation(t *testing.T) {
	all := currency.All()
	i := 0
	for cur := range currency.AllSeq() {
		if i >= len(all) || all[i].Code != cur.Code || !slices.Equal(all[i].Countries, cur.Countries) {
			t.Fatalf("catalog and iterator disagree at index %d", i)
		}
		if len(cur.Countries) > 0 {
			want := cur.Countries[0]
			cur.Countries[0] = ""
			if all[i].Countries[0] != want {
				t.Fatalf("%s: All and AllSeq share countries", cur.Code)
			}
			all[i].Countries[0] = ""
			if got := currency.CountriesFor(cur.Code); len(got) == 0 || got[0] != want {
				t.Fatalf("%s: caller mutated catalog", cur.Code)
			}
		}
		i++
	}
	if i != len(all) || i == 0 {
		t.Fatalf("iterator yielded %d of %d currencies", i, len(all))
	}
}

func TestUnknownCurrencyLookups(t *testing.T) {
	if _, ok := currency.ByCode("!"); ok {
		t.Error("invalid code accepted")
	}
	if _, ok := currency.ByNumeric("xyz"); ok {
		t.Error("invalid numeric code accepted")
	}
	for _, name := range []string{" ", "unknown currency"} {
		if _, ok := currency.ByName(name); ok {
			t.Errorf("unknown name %q accepted", name)
		}
	}
	if currency.ByCountry("ZZ") != nil || currency.CountriesFor("!") != nil {
		t.Error("expected no results for unknown codes")
	}
	if !slices.Equal(currency.HistoricalByCountry(" br "), currency.HistoricalByCountry("BR")) {
		t.Error("historical country lookup failed to normalize input")
	}
}
