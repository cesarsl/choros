// Package names provides per-locale country, region, group, currency, language,
// and script display names plus native endonyms from Unicode CLDR across 24
// locales (20 base languages plus en-GB, es-419, pt-PT, and zh-Hant), with
// BCP 47 fallback resolution and Unicode case-/diacritic-insensitive reverse lookups.
package names

import (
	"slices"
	"strings"
	"sync"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/currency"
	"github.com/cesarsl/choros/group"
	"github.com/cesarsl/choros/internal/textfold"
	"github.com/cesarsl/choros/locale"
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
		if script == "" && len(p) == 4 && textfold.IsASCIIAlpha(p) {
			script = textfold.TitleCaseASCII(p)
			continue
		}
		if region == "" && ((len(p) == 2 && textfold.IsASCIIAlpha(p)) || (len(p) == 3 && textfold.IsASCIIDigit(p))) {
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

// SupportedLocales returns a copy of the CLDR locale tags included in this package.
func SupportedLocales() []choros.LanguageCode {
	return slices.Clone(supportedLocales)
}

func lookupLocale[K comparable, V any](table map[choros.LanguageCode]map[K]V, key K, lang choros.LanguageCode) (V, bool) {
	if entries, ok := table[lang]; ok {
		if v, found := entries[key]; found {
			return v, true
		}
	}
	for _, cand := range fallbackChain(lang) {
		if entries, ok := table[cand]; ok {
			if v, found := entries[key]; found {
				return v, true
			}
		}
	}
	var zero V
	return zero, false
}

// Get returns the localized Entry for the given country and BCP 47 language tag,
// resolving script and region subtags via a BCP 47 fallback chain (for example,
// "zh-Hant-TW" -> "zh-Hant" -> "zh", or "es-CO" -> "es").
func Get(code choros.Alpha2, lang choros.LanguageCode) (Entry, bool) {
	if !code.IsValid() {
		code = choros.Alpha2(strings.ToUpper(strings.TrimSpace(string(code))))
	}
	return lookupLocale(byLocale, code, lang)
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
	if !code.IsValid() {
		code = choros.RegionCode(strings.TrimSpace(string(code)))
	}
	return lookupLocale(regionsByLocale, code, lang)
}

// Group returns the localized CLDR display name for CLDR-recognized grouping codes
// ("EU", "EZ", "UN") in the given BCP 47 locale using BCP 47 fallback.
func Group(code group.Code, lang choros.LanguageCode) (string, bool) {
	if !code.IsValid() {
		code = group.Code(strings.ToUpper(strings.TrimSpace(string(code))))
	}
	return lookupLocale(groupsByLocale, code, lang)
}

// Currency returns the localized CLDR display name for the given ISO 4217 currency code
// (e.g. "BRL" in "pt" -> "Real brasileiro", "JPY" in "ja" -> "日本円") using BCP 47 fallback.
func Currency(code currency.Code, lang choros.LanguageCode) (string, bool) {
	if name, ok := lookupLocale(currenciesByLocale, code, lang); ok {
		return name, true
	}
	norm := currency.Code(strings.ToUpper(strings.TrimSpace(string(code))))
	if norm == code {
		return "", false
	}
	return lookupLocale(currenciesByLocale, norm, lang)
}

// Language returns the localized CLDR display name for the given ISO 639 language code
// (e.g. "pt" in "en" -> "Portuguese", "de" in "pt" -> "alemão") using BCP 47 fallback.
// ISO 639-2/3 aliases (such as "por" for "pt") are resolved to their canonical code.
func Language(code choros.LanguageCode, lang choros.LanguageCode) (string, bool) {
	if name, ok := lookupLocale(languagesByLocale, code, lang); ok {
		return name, true
	}
	if l, ok := locale.ByLanguage(code); ok && l.Code != code {
		return lookupLocale(languagesByLocale, l.Code, lang)
	}
	return "", false
}

// Script returns the localized CLDR display name for the given ISO 15924 script code
// (e.g. "Cyrl" in "pt" -> "cirílico", "Hant" in "en" -> "Traditional") using BCP 47 fallback.
func Script(code locale.ScriptCode, lang choros.LanguageCode) (string, bool) {
	if name, ok := lookupLocale(scriptsByLocale, code, lang); ok {
		return name, true
	}
	norm := locale.ScriptCode(textfold.TitleCaseASCII(strings.TrimSpace(string(code))))
	if norm == code {
		return "", false
	}
	return lookupLocale(scriptsByLocale, norm, lang)
}

// NativeCountry returns the CLDR native endonym for a country in its preferred
// official language (e.g. "DE" -> "Deutschland", "GR" -> "Ελλάδα", "JP" -> "日本").
func NativeCountry(code choros.Alpha2) (string, bool) {
	if name, ok := nativeCountries[code]; ok {
		return name, true
	}
	norm := choros.Alpha2(strings.ToUpper(strings.TrimSpace(string(code))))
	if norm == code {
		return "", false
	}
	name, ok := nativeCountries[norm]
	return name, ok
}

// NativeLanguage returns the CLDR native endonym for an ISO 639 language code
// (e.g. "de" -> "Deutsch", "el" -> "Ελληνικά", "ja" -> "日本語"). ISO 639-2/3
// aliases such as "por" are resolved to their canonical code.
func NativeLanguage(code choros.LanguageCode) (string, bool) {
	if name, ok := nativeLanguages[code]; ok {
		return name, true
	}
	if l, ok := locale.ByLanguage(code); ok && l.Code != code {
		name, ok := nativeLanguages[l.Code]
		return name, ok
	}
	return "", false
}

// Tag formats a parsed BCP 47 locale.Tag into a localized display name in lang
// using CLDR language, script, and country/region names (e.g. "pt-BR" in "en"
// -> "Portuguese (Brazil)", "zh-Hant-TW" in "en" -> "Chinese (Traditional, Taiwan)").
func Tag(tag locale.Tag, lang choros.LanguageCode) (string, bool) {
	base, ok := Language(tag.Language, lang)
	if !ok {
		return "", false
	}
	var qualifiers []string
	if tag.Script != "" {
		if sc, ok := Script(tag.Script, lang); ok {
			qualifiers = append(qualifiers, sc)
		} else {
			qualifiers = append(qualifiers, string(tag.Script))
		}
	}
	if tag.Region != "" {
		if cn, ok := Country(tag.Region, lang); ok {
			qualifiers = append(qualifiers, cn)
		} else {
			qualifiers = append(qualifiers, string(tag.Region))
		}
	} else if tag.RegionM49 != "" {
		if rn, ok := Region(tag.RegionM49, lang); ok {
			qualifiers = append(qualifiers, rn)
		} else {
			qualifiers = append(qualifiers, string(tag.RegionM49))
		}
	}
	if len(qualifiers) == 0 {
		return base, true
	}
	return base + " (" + strings.Join(qualifiers, ", ") + ")", true
}

// CountryByName looks up a choros.Country by its localized name, short name, or variant in the
// given BCP 47 locale (resolving via the fallback chain, case- and diacritic-insensitive).
func CountryByName(name string, lang choros.LanguageCode) (choros.Country, bool) {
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

// CountryByAnyName looks up a choros.Country by its localized name across all supported locales
// (case- and diacritic-insensitive, Unicode-aware) in O(1) time.
func CountryByAnyName(name string) (choros.Country, bool) {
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

type reverseIndex[K comparable] struct {
	byLocale map[choros.LanguageCode]map[string]K
	byAny    map[string]K
}

func buildReverseIndex[K ~string](
	table map[choros.LanguageCode]map[K]string,
	prefer func(candidate, existing K) bool,
) reverseIndex[K] {
	idx := reverseIndex[K]{
		byLocale: make(map[choros.LanguageCode]map[string]K, len(supportedLocales)),
		byAny:    make(map[string]K),
	}
	insert := func(m map[string]K, k string, code K) {
		if existing, exists := m[k]; !exists || prefer(code, existing) {
			m[k] = code
		}
	}
	for _, loc := range supportedLocales {
		entries := table[loc]
		codes := make([]K, 0, len(entries))
		for code := range entries {
			codes = append(codes, code)
		}
		slices.Sort(codes)
		locIdx := make(map[string]K, len(codes)*2)
		for _, code := range codes {
			name := entries[code]
			if name == "" {
				continue
			}
			k := strings.ToLower(name)
			insert(locIdx, k, code)
			insert(idx.byAny, k, code)
			if folded := textfold.Fold(name); folded != "" && folded != k {
				insert(locIdx, folded, code)
				insert(idx.byAny, folded, code)
			}
		}
		idx.byLocale[loc] = locIdx
	}
	return idx
}

func lookupReverse[K comparable](m map[string]K, key, folded string) (K, bool) {
	if code, ok := m[key]; ok {
		return code, true
	}
	if folded != key {
		if code, ok := m[folded]; ok {
			return code, true
		}
	}
	var zero K
	return zero, false
}

var currencyReverse = sync.OnceValue(func() reverseIndex[currency.Code] {
	return buildReverseIndex(currenciesByLocale, func(candidate, existing currency.Code) bool {
		return len(currency.CountriesFor(candidate)) > 0 && len(currency.CountriesFor(existing)) == 0
	})
})

var languageReverse = sync.OnceValue(func() reverseIndex[choros.LanguageCode] {
	return buildReverseIndex(languagesByLocale, func(candidate, existing choros.LanguageCode) bool {
		return len(candidate) < len(existing)
	})
})

var scriptReverse = sync.OnceValue(func() reverseIndex[locale.ScriptCode] {
	return buildReverseIndex(scriptsByLocale, func(candidate, existing locale.ScriptCode) bool {
		return false
	})
})

// CurrencyByName looks up a currency.Currency by its localized CLDR display name in
// the given BCP 47 locale (resolving via the fallback chain, case- and diacritic-insensitive).
func CurrencyByName(name string, lang choros.LanguageCode) (currency.Currency, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		return currency.Currency{}, false
	}
	folded := textfold.Fold(key)
	rev := currencyReverse()
	if m, ok := rev.byLocale[lang]; ok {
		if code, found := lookupReverse(m, key, folded); found {
			return currency.ByCode(code)
		}
	}
	for _, cand := range fallbackChain(lang) {
		if m, ok := rev.byLocale[cand]; ok {
			if code, found := lookupReverse(m, key, folded); found {
				return currency.ByCode(code)
			}
		}
	}
	return currency.Currency{}, false
}

// CurrencyByAnyName looks up a currency.Currency by its localized CLDR display name
// across all supported locales (case- and diacritic-insensitive).
func CurrencyByAnyName(name string) (currency.Currency, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		return currency.Currency{}, false
	}
	if code, found := lookupReverse(currencyReverse().byAny, key, textfold.Fold(key)); found {
		return currency.ByCode(code)
	}
	return currency.Currency{}, false
}

// LanguageByName looks up a locale.Language by its localized CLDR display name in
// the given BCP 47 locale (resolving via the fallback chain, case- and diacritic-insensitive).
func LanguageByName(name string, lang choros.LanguageCode) (locale.Language, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		return locale.Language{}, false
	}
	folded := textfold.Fold(key)
	rev := languageReverse()
	if m, ok := rev.byLocale[lang]; ok {
		if code, found := lookupReverse(m, key, folded); found {
			return locale.ByLanguage(code)
		}
	}
	for _, cand := range fallbackChain(lang) {
		if m, ok := rev.byLocale[cand]; ok {
			if code, found := lookupReverse(m, key, folded); found {
				return locale.ByLanguage(code)
			}
		}
	}
	return locale.Language{}, false
}

// LanguageByAnyName looks up a locale.Language by its localized CLDR display name
// across all supported locales (case- and diacritic-insensitive).
func LanguageByAnyName(name string) (locale.Language, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		return locale.Language{}, false
	}
	if code, found := lookupReverse(languageReverse().byAny, key, textfold.Fold(key)); found {
		return locale.ByLanguage(code)
	}
	return locale.Language{}, false
}

// ScriptByName looks up a locale.Script by its localized CLDR display name in
// the given BCP 47 locale (resolving via the fallback chain, case- and diacritic-insensitive).
func ScriptByName(name string, lang choros.LanguageCode) (locale.Script, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		return locale.Script{}, false
	}
	folded := textfold.Fold(key)
	rev := scriptReverse()
	if m, ok := rev.byLocale[lang]; ok {
		if code, found := lookupReverse(m, key, folded); found {
			return locale.ByScript(code)
		}
	}
	for _, cand := range fallbackChain(lang) {
		if m, ok := rev.byLocale[cand]; ok {
			if code, found := lookupReverse(m, key, folded); found {
				return locale.ByScript(code)
			}
		}
	}
	return locale.Script{}, false
}

// ScriptByAnyName looks up a locale.Script by its localized CLDR display name
// across all supported locales (case- and diacritic-insensitive).
func ScriptByAnyName(name string) (locale.Script, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		return locale.Script{}, false
	}
	if code, found := lookupReverse(scriptReverse().byAny, key, textfold.Fold(key)); found {
		return locale.ByScript(code)
	}
	return locale.Script{}, false
}
