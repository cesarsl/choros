// Package names provides per-locale country and territory display names from Unicode CLDR
// across 20 major world languages, with bidirectional Unicode case-insensitive lookups.
package names

import (
	"slices"
	"strings"

	"github.com/cesarsl/choros"
)

// Entry holds the localized CLDR display names for a country or territory in a given locale.
type Entry struct {
	Name    string `json:"name"`
	Short   string `json:"short,omitempty"`
	Variant string `json:"variant,omitempty"`
}

func normalizeLocale(lang choros.LanguageCode) choros.LanguageCode {
	s := strings.ToLower(strings.TrimSpace(string(lang)))
	if idx := strings.IndexAny(s, "-_"); idx > 0 {
		s = s[:idx]
	}
	return choros.LanguageCode(s)
}

// SupportedLocales returns a copy of the ISO 639-1 locale codes included in this package.
func SupportedLocales() []choros.LanguageCode {
	return slices.Clone(supportedLocales)
}

// Get returns the localized Entry for the given country and language (accepting base
// codes like "pt" as well as BCP 47 tags like "pt-BR").
func Get(code choros.Alpha2, lang choros.LanguageCode) (Entry, bool) {
	entries, ok := byLocale[normalizeLocale(lang)]
	if !ok {
		return Entry{}, false
	}
	e, ok := entries[code]
	return e, ok
}

// Country returns the primary localized display name for the given country and language.
func Country(code choros.Alpha2, lang choros.LanguageCode) (string, bool) {
	e, ok := Get(code, lang)
	if !ok || e.Name == "" {
		return "", false
	}
	return e.Name, true
}

// Short returns the localized short name for the given country and language,
// falling back to the primary localized Name when no distinct short form exists.
func Short(code choros.Alpha2, lang choros.LanguageCode) (string, bool) {
	e, ok := Get(code, lang)
	if !ok {
		return "", false
	}
	if e.Short != "" {
		return e.Short, true
	}
	return e.Name, e.Name != ""
}

// ByName looks up a choros.Country by its localized name, short name, or variant in the
// given locale (case-insensitive, Unicode-aware) in O(1) time.
func ByName(name string, lang choros.LanguageCode) (choros.Country, bool) {
	idx, ok := byLocaleName[normalizeLocale(lang)]
	if !ok {
		return choros.Country{}, false
	}
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		return choros.Country{}, false
	}
	a2, ok := idx[key]
	if !ok {
		return choros.Country{}, false
	}
	return choros.ByAlpha2(a2)
}

// ByAnyName looks up a choros.Country by its localized name across all supported locales
// (case-insensitive, Unicode-aware) in O(1) time.
func ByAnyName(name string) (choros.Country, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		return choros.Country{}, false
	}
	a2, ok := byAnyName[key]
	if !ok {
		return choros.Country{}, false
	}
	return choros.ByAlpha2(a2)
}
