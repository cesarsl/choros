// Package names provides per-locale country and territory display names from Unicode CLDR
// across 24 locales (20 base languages plus en-GB, es-419, pt-PT, and zh-Hant), with
// BCP 47 fallback resolution and Unicode case-insensitive reverse lookups.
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

var es419Regions = map[string]bool{
	"AR": true, "BO": true, "BR": true, "BZ": true, "CL": true, "CO": true,
	"CR": true, "CU": true, "DO": true, "EC": true, "GT": true, "HN": true,
	"MX": true, "NI": true, "PA": true, "PE": true, "PR": true, "PY": true,
	"SV": true, "US": true, "UY": true, "VE": true,
}

// fallbackChain builds an ordered, deduplicated list of candidate locale keys
// from most specific to least specific using BCP 47 subtags and CLDR parentLocales:
// exact -> lang-Script -> lang-Region -> (zh-TW/HK/MO -> zh-Hant, es-LatAm -> es-419) -> lang.
func fallbackChain(tag choros.LanguageCode) []choros.LanguageCode {
	raw := strings.TrimSpace(string(tag))
	if raw == "" {
		return nil
	}
	parts := strings.Split(strings.ReplaceAll(raw, "_", "-"), "-")
	lang := strings.ToLower(parts[0])
	if lang == "" {
		return nil
	}

	var script, region string
	for _, p := range parts[1:] {
		if script == "" && len(p) == 4 && isAllAlpha(p) {
			script = strings.ToUpper(p[:1]) + strings.ToLower(p[1:])
			continue
		}
		if region == "" && ((len(p) == 2 && isAllAlpha(p)) || (len(p) == 3 && isAllDigit(p))) {
			region = strings.ToUpper(p)
			continue
		}
	}

	var chain []choros.LanguageCode
	add := func(k string) {
		c := choros.LanguageCode(k)
		if !slices.Contains(chain, c) {
			chain = append(chain, c)
		}
	}

	if script != "" && region != "" {
		add(lang + "-" + script + "-" + region)
	}
	if script != "" {
		add(lang + "-" + script)
	}
	if region != "" {
		add(lang + "-" + region)
		if lang == "zh" && (region == "TW" || region == "HK" || region == "MO") {
			add("zh-Hant")
		} else if lang == "es" && es419Regions[region] {
			add("es-419")
		}
	}
	add(lang)
	return chain
}

func isAllAlpha(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) {
			return false
		}
	}
	return len(s) > 0
}

func isAllDigit(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return len(s) > 0
}

// SupportedLocales returns a copy of the CLDR locale tags included in this package.
func SupportedLocales() []choros.LanguageCode {
	return slices.Clone(supportedLocales)
}

// Get returns the localized Entry for the given country and BCP 47 language tag,
// resolving script and region subtags via a BCP 47 fallback chain (for example,
// "zh-Hant-TW" -> "zh-Hant" -> "zh", or "es-CO" -> "es").
func Get(code choros.Alpha2, lang choros.LanguageCode) (Entry, bool) {
	if entries, ok := byLocale[lang]; ok {
		e, found := entries[code]
		return e, found
	}
	for _, cand := range fallbackChain(lang) {
		if entries, ok := byLocale[cand]; ok {
			if e, found := entries[code]; found {
				return e, true
			}
		}
	}
	return Entry{}, false
}

// Country returns the primary localized display name for the given country and BCP 47 tag.
func Country(code choros.Alpha2, lang choros.LanguageCode) (string, bool) {
	e, ok := Get(code, lang)
	if !ok || e.Name == "" {
		return "", false
	}
	return e.Name, true
}

// Short returns the localized short name for the given country and BCP 47 tag,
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
// given BCP 47 locale (resolving via the fallback chain, case-insensitive, Unicode-aware).
func ByName(name string, lang choros.LanguageCode) (choros.Country, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		return choros.Country{}, false
	}
	if idx, ok := byLocaleName[lang]; ok {
		if a2, found := idx[key]; found {
			return choros.ByAlpha2(a2)
		}
	}
	for _, cand := range fallbackChain(lang) {
		if idx, ok := byLocaleName[cand]; ok {
			if a2, found := idx[key]; found {
				return choros.ByAlpha2(a2)
			}
		}
	}
	return choros.Country{}, false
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
