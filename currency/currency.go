// Package currency provides ISO 4217 currency metadata (alpha code, numeric code,
// symbol, minor units) with bidirectional lookups to and from countries.
package currency

import (
	"iter"
	"slices"
	"strings"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/internal/textfold"
)

// Code is an alias for choros.CurrencyCode representing an ISO 4217 3-letter currency code.
type Code = choros.CurrencyCode

// Currency represents an ISO 4217 currency.
type Currency struct {
	Code       Code            `json:"code"`
	Numeric    string          `json:"numeric"`
	Name       string          `json:"name"`
	Symbol     string          `json:"symbol"`
	MinorUnits int             `json:"minor_units"`
	Countries  []choros.Alpha2 `json:"countries,omitempty"`
}

// HistoricalEntry records a formerly used legal-tender currency for a country
// along with its ISO 8601 validity dates from Unicode CLDR currencyData.
type HistoricalEntry struct {
	Code Code   `json:"code"`
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`
}

func lookupIndex(code Code) (int, bool) {
	if idx, ok := byCode[code]; ok {
		return idx, true
	}
	idx, ok := byCode[Code(textfold.UpperASCII(strings.TrimSpace(string(code))))]
	return idx, ok
}

func normCountry(country choros.Alpha2) choros.Alpha2 {
	if _, ok := byCountry[country]; ok {
		return country
	}
	return choros.Alpha2(textfold.UpperASCII(strings.TrimSpace(string(country))))
}

// IsValid reports whether code is a recognized canonical ISO 4217 currency code
// in the dataset (uppercase ASCII, e.g. "BRL", "USD").
func IsValid(code Code) bool {
	_, ok := byCode[code]
	return ok
}

func cloneCurrency(c Currency) Currency {
	c.Countries = slices.Clone(c.Countries)
	return c
}

// ByCode returns the Currency matching the given ISO 4217 alpha-3 code in O(1) time.
func ByCode(code Code) (Currency, bool) {
	idx, ok := lookupIndex(code)
	if !ok {
		return Currency{}, false
	}
	return cloneCurrency(allCurrencies[idx]), true
}

// ByNumeric returns the Currency matching the given ISO 4217 3-digit numeric code in O(1) time.
func ByNumeric(numeric string) (Currency, bool) {
	code, ok := byNumeric[strings.TrimSpace(numeric)]
	if !ok {
		return Currency{}, false
	}
	return cloneCurrency(allCurrencies[byCode[code]]), true
}

// ByName returns the Currency matching the given English currency name
// (case- and diacritic-insensitive) in O(1) time.
func ByName(name string) (Currency, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		return Currency{}, false
	}
	if code, ok := byName[key]; ok {
		return cloneCurrency(allCurrencies[byCode[code]]), true
	}
	if folded := textfold.Fold(key); folded != key {
		if code, ok := byName[folded]; ok {
			return cloneCurrency(allCurrencies[byCode[code]]), true
		}
	}
	return Currency{}, false
}

// ByCountry returns all currencies used in the given country.
func ByCountry(country choros.Alpha2) []Currency {
	codes := byCountry[normCountry(country)]
	if len(codes) == 0 {
		return nil
	}
	out := make([]Currency, len(codes))
	for i, c := range codes {
		out[i] = cloneCurrency(allCurrencies[byCode[c]])
	}
	return out
}

// CountriesFor returns a copy of the ISO 3166-1 alpha-2 country codes that use the given currency.
func CountriesFor(code Code) []choros.Alpha2 {
	idx, ok := lookupIndex(code)
	if !ok {
		return nil
	}
	return slices.Clone(allCurrencies[idx].Countries)
}

// HistoricalByCountry returns formerly used currencies for country (with validity dates)
// ordered chronologically from Unicode CLDR currencyData.
func HistoricalByCountry(country choros.Alpha2) []HistoricalEntry {
	if list, ok := historicalByCountry[country]; ok {
		return slices.Clone(list)
	}
	return slices.Clone(historicalByCountry[choros.Alpha2(textfold.UpperASCII(strings.TrimSpace(string(country))))])
}

// All returns a deep-copied slice of all ISO 4217 currencies.
func All() []Currency {
	out := make([]Currency, len(allCurrencies))
	for i, c := range allCurrencies {
		out[i] = cloneCurrency(c)
	}
	return out
}

// AllSeq returns an iterator over all ISO 4217 currencies without allocating the full slice.
func AllSeq() iter.Seq[Currency] {
	return func(yield func(Currency) bool) {
		for _, c := range allCurrencies {
			if !yield(cloneCurrency(c)) {
				return
			}
		}
	}
}
