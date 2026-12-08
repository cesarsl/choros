package choros

import (
	"slices"
	"strings"
)

// ByAlpha2 returns the Country matching the given ISO 3166-1 alpha-2 code in O(1) time.
func ByAlpha2(code Alpha2) (Country, bool) {
	c, ok := byAlpha2[code]
	return c, ok
}

// ByAlpha3 returns the Country matching the given ISO 3166-1 alpha-3 code in O(1) time.
func ByAlpha3(code Alpha3) (Country, bool) {
	c, ok := byAlpha3[code]
	return c, ok
}

// ByNumeric returns the Country matching the given ISO 3166-1 numeric-3 code in O(1) time.
// Leading zeros are significant (e.g. "076" for Brazil).
func ByNumeric(code Numeric) (Country, bool) {
	c, ok := byNumeric[code]
	return c, ok
}

// ByName returns the Country matching the given English name, official name, or common alias
// (case-insensitive) in O(1) time.
func ByName(name string) (Country, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		return Country{}, false
	}
	a2, ok := byName[key]
	if !ok {
		return Country{}, false
	}
	return byAlpha2[a2], true
}

// ByRegionM49 returns all countries belonging to the given UN M.49 region or subregion code.
func ByRegionM49(code RegionCode) []Country {
	codes := byRegion[code]
	if len(codes) == 0 {
		return nil
	}
	out := make([]Country, len(codes))
	for i, a2 := range codes {
		out[i] = byAlpha2[a2]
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
		out[i] = byAlpha2[a2]
	}
	return out
}

// ByCurrency returns all countries that use the given ISO 4217 currency code.
func ByCurrency(code CurrencyCode) []Country {
	codes := byCurrency[code]
	if len(codes) == 0 {
		return nil
	}
	out := make([]Country, len(codes))
	for i, a2 := range codes {
		out[i] = byAlpha2[a2]
	}
	return out
}

// ByLanguage returns all countries where the given ISO 639 language code is spoken/official.
func ByLanguage(code LanguageCode) []Country {
	codes := byLanguage[code]
	if len(codes) == 0 {
		return nil
	}
	out := make([]Country, len(codes))
	for i, a2 := range codes {
		out[i] = byAlpha2[a2]
	}
	return out
}

// RegionByCode returns the UN M.49 Region metadata for the given region code.
func RegionByCode(code RegionCode) (Region, bool) {
	r, ok := regionsByCode[code]
	return r, ok
}

// All returns a copy of all ISO 3166-1 countries and territories sorted by Alpha2 code.
func All() []Country {
	return slices.Clone(allCountries)
}
