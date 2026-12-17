package currency_test

import (
	"slices"
	"testing"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/currency"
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
}

func BenchmarkCurrencyByCode(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := currency.ByCode("BRL"); !ok {
			b.Fatal("expected BRL")
		}
	}
}
