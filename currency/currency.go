// Package currency provides ISO 4217 currency metadata (alpha code, numeric code,
// symbol, minor units) with bidirectional lookups to and from countries.
package currency

import (
	"iter"
	"slices"
	"strings"

	"github.com/cesarsl/choros"
)

// CurrencyCode is an alias for choros.CurrencyCode representing an ISO 4217 3-letter currency code.
type CurrencyCode = choros.CurrencyCode

// Currency represents an ISO 4217 currency.
type Currency struct {
	Code       CurrencyCode    `json:"code"`
	Numeric    string          `json:"numeric"`
	Name       string          `json:"name"`
	Symbol     string          `json:"symbol"`
	MinorUnits int             `json:"minor_units"`
	Countries  []choros.Alpha2 `json:"countries,omitempty"`
}

// IsValid reports whether code is a recognized ISO 4217 currency code in the dataset.
func IsValid(code CurrencyCode) bool {
	_, ok := byCode[code]
	return ok
}

func cloneCurrency(c Currency) Currency {
	c.Countries = slices.Clone(c.Countries)
	return c
}

// ByCode returns the Currency matching the given ISO 4217 alpha-3 code in O(1) time.
func ByCode(code CurrencyCode) (Currency, bool) {
	c, ok := byCode[code]
	if !ok {
		return Currency{}, false
	}
	return cloneCurrency(c), true
}

// ByNumeric returns the Currency matching the given ISO 4217 3-digit numeric code in O(1) time.
func ByNumeric(numeric string) (Currency, bool) {
	code, ok := byNumeric[strings.TrimSpace(numeric)]
	if !ok {
		return Currency{}, false
	}
	return cloneCurrency(byCode[code]), true
}

// ByName returns the Currency matching the given English currency name (case-insensitive) in O(1) time.
func ByName(name string) (Currency, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		return Currency{}, false
	}
	code, ok := byName[key]
	if !ok {
		return Currency{}, false
	}
	return cloneCurrency(byCode[code]), true
}

// ByCountry returns all currencies used in the given country.
func ByCountry(country choros.Alpha2) []Currency {
	codes := byCountry[country]
	if len(codes) == 0 {
		return nil
	}
	out := make([]Currency, len(codes))
	for i, c := range codes {
		out[i] = cloneCurrency(byCode[c])
	}
	return out
}

// CountriesFor returns a copy of the ISO 3166-1 alpha-2 country codes that use the given currency.
func CountriesFor(code CurrencyCode) []choros.Alpha2 {
	c, ok := byCode[code]
	if !ok {
		return nil
	}
	return slices.Clone(c.Countries)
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
