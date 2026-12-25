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

// Currency represents an ISO 4217 currency. MinorUnits is the number of decimal
// places from CLDR where available. It can differ from the ISO 4217 minor unit:
// HUF has 0 here, so an amount of 100 means 100 forints.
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
	idx, ok := byCode.Get(code)
	if !ok {
		idx, ok = byCode.Get(Code(textfold.Code(string(code))))
	}
	return idx, ok
}

// IsValid reports whether code is a recognized canonical ISO 4217 currency code
// in the dataset (uppercase ASCII, e.g. "BRL", "USD").
func IsValid(code Code) bool {
	_, ok := byCode.Get(code)
	return ok
}

func cloneCurrency(c Currency) Currency {
	c.Countries = slices.Clone(c.Countries)
	return c
}

// ByCode returns the Currency matching the given ISO 4217 alpha-3 code.
func ByCode(code Code) (Currency, bool) {
	idx, ok := lookupIndex(code)
	if !ok {
		return Currency{}, false
	}
	return cloneCurrency(allCurrencies[idx]), true
}

// ByNumeric returns the Currency matching the given ISO 4217 3-digit numeric code.
func ByNumeric(numeric string) (Currency, bool) {
	code, ok := byNumeric.Get(strings.TrimSpace(numeric))
	if !ok {
		return Currency{}, false
	}
	idx, _ := byCode.Get(code)
	return cloneCurrency(allCurrencies[idx]), true
}

// ByName returns the Currency matching the given English currency name
// (case- and diacritic-insensitive).
func ByName(name string) (Currency, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		return Currency{}, false
	}
	if code, ok := byName.Get(key); ok {
		idx, _ := byCode.Get(code)
		return cloneCurrency(allCurrencies[idx]), true
	}
	if folded := textfold.Fold(key); folded != key {
		if code, ok := byName.Get(folded); ok {
			idx, _ := byCode.Get(code)
			return cloneCurrency(allCurrencies[idx]), true
		}
	}
	return Currency{}, false
}

// ByCountry returns all currencies used in the given country.
func ByCountry(country choros.Alpha2) []Currency {
	codes, ok := byCountry.Get(country)
	if !ok {
		codes, _ = byCountry.Get(choros.Alpha2(textfold.Code(string(country))))
	}
	if len(codes) == 0 {
		return nil
	}
	out := make([]Currency, len(codes))
	for i, c := range codes {
		idx, _ := byCode.Get(c)
		out[i] = cloneCurrency(allCurrencies[idx])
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
	entries, ok := historicalByCountry.Get(country)
	if !ok {
		entries, _ = historicalByCountry.Get(choros.Alpha2(textfold.Code(string(country))))
	}
	return slices.Clone(entries)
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
