// Package names provides per-locale country and territory display names from Unicode CLDR
// across 24 locales (20 base languages plus en-GB, es-419, pt-PT, and zh-Hant), with
// BCP 47 fallback resolution and Unicode case-insensitive reverse lookups.
package names

import (
	"slices"
	"strings"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/group"
	"github.com/cesarsl/choros/internal/textfold"
)

// Entry holds the localized CLDR display names for a country or territory in a given locale.
type Entry struct {
	Name    string `json:"name"`
	Short   string `json:"short,omitempty"`
	Variant string `json:"variant,omitempty"`
}

// fallbackChain builds an ordered, deduplicated list of candidate locale keys
// from most specific to least specific using BCP 47 subtags and CLDR parentLocales:
// exact -> parentLocales[exact] -> lang-Script -> lang-Region -> (zh-TW/HK/MO -> zh-Hant) -> lang.
func fallbackChain(tag choros.LanguageCode) []choros.LanguageCode {
	raw := strings.TrimSpace(string(tag))
	if raw == "" {
		return nil
	}
	var lang, script, region string
	first := true
	for p := range strings.SplitSeq(strings.ReplaceAll(raw, "_", "-"), "-") {
		if first {
			lang = strings.ToLower(p)
			first = false
			if lang == "" {
				return nil
			}
			continue
		}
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
		full := lang + "-" + script + "-" + region
		add(full)
		if p, ok := parentLocales[choros.LanguageCode(full)]; ok {
			add(string(p))
		}
	}
	if script != "" {
		ls := lang + "-" + script
		add(ls)
		if p, ok := parentLocales[choros.LanguageCode(ls)]; ok {
			add(string(p))
		}
	}
	if region != "" {
		lr := lang + "-" + region
		add(lr)
		if p, ok := parentLocales[choros.LanguageCode(lr)]; ok {
			add(string(p))
		}
		if lang == "zh" && (region == "TW" || region == "HK" || region == "MO") {
			add("zh-Hant")
		}
	}
	if p, ok := parentLocales[choros.LanguageCode(lang)]; ok {
		add(string(p))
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

// Region returns the localized CLDR display name for the given UN M.49 region code
// (e.g. "005" in "pt" -> "América do Sul", "150" in "de" -> "Europa") using BCP 47 fallback.
func Region(code choros.RegionCode, lang choros.LanguageCode) (string, bool) {
	if entries, ok := regionsByLocale[lang]; ok {
		if name, found := entries[code]; found {
			return name, true
		}
	}
	for _, cand := range fallbackChain(lang) {
		if entries, ok := regionsByLocale[cand]; ok {
			if name, found := entries[code]; found {
				return name, true
			}
		}
	}
	return "", false
}

// Group returns the localized CLDR display name for CLDR-recognized grouping codes
// ("EU", "EZ", "UN") in the given BCP 47 locale using BCP 47 fallback.
func Group(code group.Code, lang choros.LanguageCode) (string, bool) {
	if entries, ok := groupsByLocale[lang]; ok {
		if name, found := entries[code]; found {
			return name, true
		}
	}
	for _, cand := range fallbackChain(lang) {
		if entries, ok := groupsByLocale[cand]; ok {
			if name, found := entries[code]; found {
				return name, true
			}
		}
	}
	return "", false
}

// ByName looks up a choros.Country by its localized name, short name, or variant in the
// given BCP 47 locale (resolving via the fallback chain, case- and diacritic-insensitive).
func ByName(name string, lang choros.LanguageCode) (choros.Country, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		return choros.Country{}, false
	}
	folded := textfold.Fold(key)
	lookup := func(idx map[string]choros.Alpha2) (choros.Country, bool) {
		if a2, found := idx[key]; found {
			return choros.ByAlpha2(a2)
		}
		if folded != key {
			if a2, found := idx[folded]; found {
				return choros.ByAlpha2(a2)
			}
		}
		return choros.Country{}, false
	}
	if idx, ok := byLocaleName[lang]; ok {
		if c, found := lookup(idx); found {
			return c, true
		}
	}
	for _, cand := range fallbackChain(lang) {
		if idx, ok := byLocaleName[cand]; ok {
			if c, found := lookup(idx); found {
				return c, true
			}
		}
	}
	return choros.Country{}, false
}

// ByAnyName looks up a choros.Country by its localized name across all supported locales
// (case- and diacritic-insensitive, Unicode-aware) in O(1) time.
func ByAnyName(name string) (choros.Country, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		return choros.Country{}, false
	}
	if a2, ok := byAnyName[key]; ok {
		return choros.ByAlpha2(a2)
	}
	if folded := textfold.Fold(key); folded != key {
		if a2, ok := byAnyName[folded]; ok {
			return choros.ByAlpha2(a2)
		}
	}
	return choros.Country{}, false
}
