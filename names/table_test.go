package names

import (
	"slices"
	"testing"

	"github.com/tabularium-orbis/choros/internal/namedata"
	tbl "github.com/tabularium-orbis/choros/internal/table"
)

func checkStrictlySorted[K ~string, V any](t *testing.T, name string, rows tbl.Table[K, V]) {
	t.Helper()
	for i := 1; i < len(rows); i++ {
		if rows[i-1].Key >= rows[i].Key {
			t.Errorf("%s: row %d key %q does not follow %q", name, i, rows[i].Key, rows[i-1].Key)
		}
	}
}

func checkLocaleTable[K ~string, V any](t *testing.T, name string, rows tbl.LocaleTable[K, V]) {
	t.Helper()
	seen := make(map[string]bool, len(rows))
	for _, lr := range rows {
		if seen[lr.Locale] {
			t.Errorf("%s: duplicate locale %q", name, lr.Locale)
		}
		seen[lr.Locale] = true
		if !slices.Contains(namedata.SupportedLocales, lr.Locale) {
			t.Errorf("%s: locale %q is not supported", name, lr.Locale)
		}
		if len(lr.Rows) == 0 {
			t.Errorf("%s: locale %q has no rows", name, lr.Locale)
		}
		checkStrictlySorted(t, name+"["+lr.Locale+"]", lr.Rows)
	}
}

func TestGeneratedTablesSorted(t *testing.T) {
	checkStrictlySorted(t, "LocaleAliases", namedata.LocaleAliases)
	checkStrictlySorted(t, "ParentLocales", namedata.ParentLocales)
	checkLocaleTable(t, "CountriesByLocale", namedata.CountriesByLocale)
	checkLocaleTable(t, "CountryByLocaleName", namedata.CountryByLocaleName)
	checkStrictlySorted(t, "CountryByAnyName", namedata.CountryByAnyName)
	checkLocaleTable(t, "RegionsByLocale", namedata.RegionsByLocale)
	checkLocaleTable(t, "GroupsByLocale", namedata.GroupsByLocale)
	checkLocaleTable(t, "CurrenciesByLocale", namedata.CurrenciesByLocale)
	checkLocaleTable(t, "CurrencySymbolsByLocale", namedata.CurrencySymbolsByLocale)
	checkLocaleTable(t, "TimezoneCitiesByLocale", namedata.TimezoneCitiesByLocale)
	checkLocaleTable(t, "LanguagesByLocale", namedata.LanguagesByLocale)
	checkLocaleTable(t, "ScriptsByLocale", namedata.ScriptsByLocale)
	checkStrictlySorted(t, "NativeCountries", namedata.NativeCountries)
	checkStrictlySorted(t, "NativeLanguages", namedata.NativeLanguages)
}

func TestCountryNameEntry(t *testing.T) {
	plain := countryName{Name: "Brazil"}
	if got := toEntry(plain); got != (Entry{Name: "Brazil"}) {
		t.Fatalf("entry without alt names = %+v", got)
	}
	alt := countryName{Name: "United States", Alt: &altNames{Short: "USA", Variant: "United States of America"}}
	want := Entry{Name: "United States", Short: "USA", Variant: "United States of America"}
	if got := toEntry(alt); got != want {
		t.Fatalf("entry with alt names = %+v; want %+v", got, want)
	}
}
