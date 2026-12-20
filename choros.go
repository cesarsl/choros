package choros

import (
	"iter"
	"math"
	"slices"
	"strings"

	"github.com/cesarsl/choros/internal/textfold"
)

func cloneCountry(c Country) Country {
	c.Aliases = slices.Clone(c.Aliases)
	c.CallingCodes = slices.Clone(c.CallingCodes)
	c.Currencies = slices.Clone(c.Currencies)
	c.Languages = slices.Clone(c.Languages)
	return c
}

func lookupAlpha2(code Alpha2) (int, bool) {
	if idx, ok := byAlpha2[code]; ok {
		return idx, true
	}
	idx, ok := byAlpha2[Alpha2(strings.ToUpper(strings.TrimSpace(string(code))))]
	return idx, ok
}

// ByAlpha2 returns the Country matching the given ISO 3166-1 alpha-2 code in O(1) time.
// Includes widely used user-assigned codes (such as "XK" for Kosovo, where Country.UserAssigned is true).
func ByAlpha2(code Alpha2) (Country, bool) {
	idx, ok := lookupAlpha2(code)
	if !ok {
		return Country{}, false
	}
	return cloneCountry(allCountries[idx]), true
}

// ByAlpha3 returns the Country matching the given ISO 3166-1 alpha-3 code in O(1) time.
func ByAlpha3(code Alpha3) (Country, bool) {
	idx, ok := byAlpha3[code]
	if !ok {
		idx, ok = byAlpha3[Alpha3(strings.ToUpper(strings.TrimSpace(string(code))))]
		if !ok {
			return Country{}, false
		}
	}
	return cloneCountry(allCountries[idx]), true
}

// ByNumeric returns the Country matching the given ISO 3166-1 numeric-3 code in O(1) time.
// Leading zeros are significant (e.g. "076" for Brazil).
func ByNumeric(code Numeric) (Country, bool) {
	idx, ok := byNumeric[code]
	if !ok {
		idx, ok = byNumeric[Numeric(strings.TrimSpace(string(code)))]
		if !ok {
			return Country{}, false
		}
	}
	return cloneCountry(allCountries[idx]), true
}

// ByIOC returns the Country matching the given International Olympic Committee (IOC)
// 3-letter code (case-insensitive, e.g. "GER" -> DE, "SUI" -> CH) in O(1) time.
func ByIOC(code string) (Country, bool) {
	key := strings.ToUpper(strings.TrimSpace(code))
	if key == "" {
		return Country{}, false
	}
	idx, ok := byIOC[key]
	if !ok {
		return Country{}, false
	}
	return cloneCountry(allCountries[idx]), true
}

// ByFIFA returns the Country matching the given FIFA 3-letter member association
// code (case-insensitive, e.g. "GER" -> DE, "KVX" -> XK, "NED" -> NL) in O(1) time.
func ByFIFA(code string) (Country, bool) {
	key := strings.ToUpper(strings.TrimSpace(code))
	if key == "" {
		return Country{}, false
	}
	idx, ok := byFIFA[key]
	if !ok {
		return Country{}, false
	}
	return cloneCountry(allCountries[idx]), true
}

// ByTLD returns the Country matching the given IANA country-code top-level domain
// (case-insensitive, with or without a leading '.', e.g. ".br", "uk", ".de") in O(1) time.
func ByTLD(tld string) (Country, bool) {
	key := strings.ToLower(strings.TrimSpace(tld))
	if key == "" {
		return Country{}, false
	}
	if key[0] != '.' {
		key = "." + key
	}
	idx, ok := byTLD[key]
	if !ok {
		return Country{}, false
	}
	return cloneCountry(allCountries[idx]), true
}

// ByVehicleCode returns the Country matching the given UN/Vienna Convention
// international vehicle registration code (case-insensitive, e.g. "D" -> DE, "UK" -> GB, "USA" -> US) in O(1) time.
func ByVehicleCode(code string) (Country, bool) {
	key := strings.ToUpper(strings.TrimSpace(code))
	if key == "" {
		return Country{}, false
	}
	idx, ok := byVehicle[key]
	if !ok {
		return Country{}, false
	}
	return cloneCountry(allCountries[idx]), true
}

// ByName returns the Country matching the given English/ISO-canonical name, official name,
// or common alias (case- and diacritic-insensitive, Unicode-aware) in O(1) time.
// Note: names are English/ISO-canonical rather than per-locale translations.
func ByName(name string) (Country, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		return Country{}, false
	}
	if a2, ok := byName[key]; ok {
		return cloneCountry(allCountries[byAlpha2[a2]]), true
	}
	folded := textfold.Fold(key)
	if folded != key {
		if a2, ok := byName[folded]; ok {
			return cloneCountry(allCountries[byAlpha2[a2]]), true
		}
	}
	return Country{}, false
}

// ByDemonym returns the Country matching the given English demonym / nationality
// (case- and diacritic-insensitive, e.g. "Brazilian" -> BR, "Dutch" -> NL, "Swiss" -> CH) in O(1) time.
func ByDemonym(demonym string) (Country, bool) {
	key := strings.ToLower(strings.TrimSpace(demonym))
	if key == "" {
		return Country{}, false
	}
	if idx, ok := byDemonym[key]; ok {
		return cloneCountry(allCountries[idx]), true
	}
	if folded := textfold.Fold(key); folded != key {
		if idx, ok := byDemonym[folded]; ok {
			return cloneCountry(allCountries[idx]), true
		}
	}
	return Country{}, false
}

// ByRegion returns all countries belonging to the given UN M.49 region or subregion code.
func ByRegion(code RegionCode) []Country {
	codes, ok := byRegion[code]
	if !ok {
		codes = byRegion[RegionCode(strings.TrimSpace(string(code)))]
	}
	if len(codes) == 0 {
		return nil
	}
	out := make([]Country, len(codes))
	for i, a2 := range codes {
		out[i] = cloneCountry(allCountries[byAlpha2[a2]])
	}
	return out
}

// ByCallingCode returns all countries using the given ITU-T E.164 calling code
// (with or without a leading '+').
func ByCallingCode(code CallingCode) []Country {
	normalized := CallingCode(strings.TrimPrefix(strings.TrimSpace(string(code)), "+"))
	codes := byCallingCode[normalized]
	if len(codes) == 0 {
		return nil
	}
	out := make([]Country, len(codes))
	for i, a2 := range codes {
		out[i] = cloneCountry(allCountries[byAlpha2[a2]])
	}
	return out
}

// ByPhoneNumber matches an international phone number (e.g. "+55 11 99999-9999",
// "+1-809-555-1234", "442079460958") against ITU-T E.164 calling codes using
// longest-prefix matching, returning the matching countries and matched CallingCode.
// For full E.164 validation and shared calling-code disambiguation (e.g. +1 NANP),
// use phone.ParseE164 in package choros/phone.
func ByPhoneNumber(phone string) ([]Country, CallingCode, bool) {
	s := strings.TrimSpace(phone)
	s = strings.TrimPrefix(s, "+")
	if s == "" {
		return nil, "", false
	}
	var digits [15]byte
	n := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9':
			if n >= len(digits) {
				return nil, "", false
			}
			digits[n] = c
			n++
		case c == ' ' || c == '-' || c == '(' || c == ')' || c == '.' || c == '\t':
			continue
		default:
			return nil, "", false
		}
	}
	if n == 0 {
		return nil, "", false
	}
	maxPrefix := min(n, 6)
	rawDigits := string(digits[:maxPrefix])
	for l := maxPrefix; l >= 1; l-- {
		cc := CallingCode(rawDigits[:l])
		if codes := byCallingCode[cc]; len(codes) > 0 {
			out := make([]Country, len(codes))
			for i, a2 := range codes {
				out[i] = cloneCountry(allCountries[byAlpha2[a2]])
			}
			return out, cc, true
		}
	}
	return nil, "", false
}

// ByCurrency returns all countries that use the given ISO 4217 currency code.
func ByCurrency(code CurrencyCode) []Country {
	codes, ok := byCurrency[code]
	if !ok {
		codes = byCurrency[CurrencyCode(strings.ToUpper(strings.TrimSpace(string(code))))]
	}
	if len(codes) == 0 {
		return nil
	}
	out := make([]Country, len(codes))
	for i, a2 := range codes {
		out[i] = cloneCountry(allCountries[byAlpha2[a2]])
	}
	return out
}

// ByLanguage returns all countries where the given ISO 639 language code is an
// official or de facto official nationwide language. For regional official languages
// or speaker-share demographics, use locale.OfficialIn or locale.SpokenIn.
func ByLanguage(code LanguageCode) []Country {
	codes, ok := byLanguage[code]
	if !ok {
		codes = byLanguage[LanguageCode(strings.ToLower(strings.TrimSpace(string(code))))]
	}
	if len(codes) == 0 {
		return nil
	}
	out := make([]Country, len(codes))
	for i, a2 := range codes {
		out[i] = cloneCountry(allCountries[byAlpha2[a2]])
	}
	return out
}

// RegionByCode returns the UN M.49 Region metadata for the given region code.
func RegionByCode(code RegionCode) (Region, bool) {
	if r, ok := regionsByCode[code]; ok {
		return r, true
	}
	r, ok := regionsByCode[RegionCode(strings.TrimSpace(string(code)))]
	return r, ok
}

// All returns a deep-copied slice of all countries and territories sorted by Alpha2 code,
// including user-assigned entries (where Country.UserAssigned is true).
// Use Official to retrieve only officially assigned ISO 3166-1 entries.
func All() []Country {
	out := make([]Country, len(allCountries))
	for i, c := range allCountries {
		out[i] = cloneCountry(c)
	}
	return out
}

// Official returns a deep-copied slice of only officially assigned ISO 3166-1 countries
// and territories (excluding user-assigned entries such as "XK").
func Official() []Country {
	out := make([]Country, 0, len(allCountries))
	for _, c := range allCountries {
		if !c.UserAssigned {
			out = append(out, cloneCountry(c))
		}
	}
	return out
}

// AllSeq returns an iterator over all countries and territories sorted by Alpha2 code
// without allocating a slice of the full dataset.
func AllSeq() iter.Seq[Country] {
	return func(yield func(Country) bool) {
		for _, c := range allCountries {
			if !yield(cloneCountry(c)) {
				return
			}
		}
	}
}

// OfficialSeq returns an iterator over only officially assigned ISO 3166-1 countries
// and territories (excluding user-assigned entries such as "XK").
func OfficialSeq() iter.Seq[Country] {
	return func(yield func(Country) bool) {
		for _, c := range allCountries {
			if c.UserAssigned {
				continue
			}
			if !yield(cloneCountry(c)) {
				return
			}
		}
	}
}

// Nearest returns the country or territory whose reference coordinates are closest
// to coords, along with the great-circle distance in kilometers.
func Nearest(coords Coordinates) (Country, float64) {
	bestIdx := -1
	bestDist := math.MaxFloat64
	for i, c := range allCountries {
		if c.Coordinates.Latitude == 0 && c.Coordinates.Longitude == 0 {
			continue
		}
		d := coords.DistanceKm(c.Coordinates)
		if d < bestDist {
			bestDist = d
			bestIdx = i
		}
	}
	if bestIdx < 0 {
		return Country{}, 0
	}
	return cloneCountry(allCountries[bestIdx]), bestDist
}
