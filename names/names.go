// Package names provides per-locale country, region, group, currency, language,
// script, and timezone exemplar-city display names, localized currency symbols,
// and native endonyms from Unicode CLDR across 26 locales (22 base languages plus
// en-GB, es-419, pt-PT, and zh-Hant), with BCP 47 fallback resolution and Unicode
// case-/diacritic-insensitive reverse lookups.
package names

import (
	"maps"
	"slices"
	"strings"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/currency"
	"github.com/tabularium-orbis/choros/group"
	"github.com/tabularium-orbis/choros/internal/lazy"
	"github.com/tabularium-orbis/choros/internal/textfold"
	"github.com/tabularium-orbis/choros/locale"
	"github.com/tabularium-orbis/choros/timezone"
)

// Entry holds the localized CLDR display names for a country or territory in a given locale.
type Entry struct {
	Name    string `json:"name"`
	Short   string `json:"short,omitempty"`
	Variant string `json:"variant,omitempty"`
}

// Cache only the bundled locales. User-supplied tags cannot grow this map.
// The returned chains are read-only.
var supportedChains = lazy.Value[map[string][]string]{Build: func() map[string][]string {
	chains := make(map[string][]string, len(supportedLocales))
	for _, tag := range supportedLocales {
		chains[tag] = buildFallbackChain(tag)
	}
	return chains
}}

func fallbackChain(tag string) []string {
	if chain, ok := supportedChains.Get()[tag]; ok {
		return chain
	}
	return buildFallbackChain(tag)
}

// buildFallbackChain builds an ordered, deduplicated list of candidate locale keys
// from most specific to least specific using BCP 47 subtags and CLDR parentLocales:
// exact -> parentLocales[exact] -> lang-Script -> lang-Region -> (zh-TW/HK/MO -> zh-Hant) -> lang.
func buildFallbackChain(tag string) []string {
	raw := strings.TrimSpace(tag)
	if raw == "" {
		return nil
	}
	var lang, script, region string
	first := true
	for p := range strings.SplitSeq(strings.ReplaceAll(raw, "_", "-"), "-") {
		if first {
			if !textfold.IsASCIIAlpha(p) {
				return nil
			}
			first = false
			lang = strings.ToLower(p)
			if canonical, ok := localeAliases[lang]; ok {
				lang = canonical
			}
			continue
		}
		// A singleton starts an extension or private-use sequence.
		if len(p) == 1 {
			break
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

	var chain []string
	add := func(k string) {
		if !slices.Contains(chain, k) {
			chain = append(chain, k)
		}
	}

	if script != "" && region != "" {
		full := lang + "-" + script + "-" + region
		add(full)
		if p, ok := parentLocales[full]; ok {
			add(p)
		}
	}
	if script != "" {
		ls := lang + "-" + script
		add(ls)
		if p, ok := parentLocales[ls]; ok {
			add(p)
		}
		if lang == "zh" && script == "Hans" {
			add("zh")
		}
	}
	if region != "" {
		lr := lang + "-" + region
		add(lr)
		if p, ok := parentLocales[lr]; ok {
			add(p)
		}
		if lang == "zh" && script == "" && (region == "TW" || region == "HK" || region == "MO") {
			add("zh-Hant")
		}
	}
	if p, ok := parentLocales[lang]; ok {
		add(p)
	}
	add(lang)
	return chain
}

// SupportedLocales returns a copy of the CLDR BCP 47 locale tags included in this package.
func SupportedLocales() []string {
	return slices.Clone(supportedLocales)
}

func lookupLocale[K comparable, V any](table map[string]map[K]V, key K, loc string) (V, bool) {
	if entries, ok := table[loc]; ok {
		if v, found := entries[key]; found {
			return v, true
		}
	}
	for _, cand := range fallbackChain(loc) {
		if entries, ok := table[cand]; ok {
			if v, found := entries[key]; found {
				return v, true
			}
		}
	}
	var zero V
	return zero, false
}

// CountryEntry returns the localized Entry (Name, Short, Variant) for the given
// country and BCP 47 locale tag, resolving script and region subtags via a BCP 47
// fallback chain (for example, "zh-Hant-TW" -> "zh-Hant" -> "zh", or "es-CO" -> "es").
func CountryEntry(code choros.Alpha2, loc string) (Entry, bool) {
	if !code.IsValid() {
		code = choros.Alpha2(textfold.UpperASCII(strings.TrimSpace(string(code))))
	}
	return lookupLocale(byLocale, code, loc)
}

// Country returns the primary localized display name for the given country and BCP 47 locale.
func Country(code choros.Alpha2, loc string) (string, bool) {
	e, ok := CountryEntry(code, loc)
	if !ok || e.Name == "" {
		return "", false
	}
	return e.Name, true
}

// CountryShort returns the localized short name for the given country and BCP 47 locale,
// falling back to the primary localized Name when no distinct short form exists.
func CountryShort(code choros.Alpha2, loc string) (string, bool) {
	e, ok := CountryEntry(code, loc)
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
func Region(code choros.RegionCode, loc string) (string, bool) {
	if !code.IsValid() {
		code = choros.RegionCode(strings.TrimSpace(string(code)))
	}
	return lookupLocale(regionsByLocale, code, loc)
}

// Group returns the localized display name for a group code in the given BCP 47 locale
// using BCP 47 fallback. CLDR names cover EU, EZ and UN. In English locales (those whose
// fallback chain reaches "en"), other groups use the catalog name (for example,
// "G7" -> "Group of Seven"). Other locales return false for those groups.
func Group(code group.Code, loc string) (string, bool) {
	if !code.IsValid() {
		code = group.Code(textfold.UpperASCII(strings.TrimSpace(string(code))))
	}
	return lookupLocale(groupsByLocale, code, loc)
}

// Currency returns the localized CLDR display name for the given ISO 4217 currency code
// (e.g. "BRL" in "pt" -> "Real brasileiro", "JPY" in "ja" -> "日本円") using BCP 47 fallback.
func Currency(code currency.Code, loc string) (string, bool) {
	if name, ok := lookupLocale(currenciesByLocale, code, loc); ok {
		return name, true
	}
	norm := currency.Code(textfold.UpperASCII(strings.TrimSpace(string(code))))
	if norm == code {
		return "", false
	}
	return lookupLocale(currenciesByLocale, norm, loc)
}

// CurrencySymbol returns the localized CLDR symbol for the given ISO 4217 currency code
// (e.g. "USD" in "en" -> "$", "USD" in "pt" -> "US$", "JPY" in "pt" -> "JP¥") using BCP 47
// fallback. Returns false when CLDR defines no distinct symbol for the locale.
func CurrencySymbol(code currency.Code, loc string) (string, bool) {
	if sym, ok := lookupLocale(currencySymbolsByLocale, code, loc); ok {
		return sym, true
	}
	norm := currency.Code(textfold.UpperASCII(strings.TrimSpace(string(code))))
	if norm == code {
		return "", false
	}
	return lookupLocale(currencySymbolsByLocale, norm, loc)
}

// FormatMinor formats an integer amount in the currency's minor units using
// country's CLDR standard currency pattern and separators (via
// currency.FormatMinorWithSymbol) with the localized CLDR currency symbol for loc.
// When loc defines no distinct symbol, the catalog symbol (or ISO 4217 code) is used.
//
// Examples:
//   - FormatMinor(123456, currency.USD, choros.BR, "pt") -> "US$ 1.234,56", true
//   - FormatMinor(123456, currency.JPY, choros.BR, "pt") -> "JP¥ 123.456", true
func FormatMinor(amountMinor int64, code currency.Code, country choros.Alpha2, loc string) (string, bool) {
	sym, _ := CurrencySymbol(code, loc)
	return currency.FormatMinorWithSymbol(amountMinor, code, country, sym)
}

// TimezoneCity returns the localized CLDR exemplar city name for an IANA timezone ID
// (e.g. "America/Sao_Paulo" in "ja" -> "サンパウロ", "America/New_York" in "pt" -> "Nova York")
// using BCP 47 fallback. Legacy IANA backward aliases are resolved to canonical IDs.
//
// CLDR omits the exemplar city when it equals the last segment of the zone ID, so
// when no explicit name exists in the fallback chain, the city is derived from the
// canonical ID: the last "/" segment with "_" replaced by spaces ("Europe/Vienna" in
// "en" -> "Vienna"). Derived names are returned only for locales whose fallback chain
// includes a bundled locale. UTC and Etc/UTC have no city.
func TimezoneCity(id timezone.ID, loc string) (string, bool) {
	if city, ok := lookupLocale(timezoneCitiesByLocale, id, loc); ok {
		return city, true
	}
	canon, ok := timezone.Canonical(string(id))
	if !ok {
		return "", false
	}
	if canon != id {
		if city, ok := lookupLocale(timezoneCitiesByLocale, canon, loc); ok {
			return city, true
		}
	}
	if !slices.ContainsFunc(fallbackChain(loc), isSupportedLocale) {
		return "", false
	}
	return derivedCityName(canon), true
}

// derivedCityName returns the CLDR exemplar city implied by omission: the last "/"
// segment of the canonical ID with underscores replaced by spaces.
func derivedCityName(id timezone.ID) string {
	s := string(id)
	if i := strings.LastIndexByte(s, '/'); i >= 0 {
		s = s[i+1:]
	}
	return strings.ReplaceAll(s, "_", " ")
}

func isSupportedLocale(tag string) bool {
	return slices.Contains(supportedLocales, tag)
}

// Language returns the localized CLDR display name for the given ISO 639 language code
// (e.g. "pt" in "en" -> "Portuguese", "de" in "pt" -> "alemão") using BCP 47 fallback.
// ISO 639-2/3 aliases (such as "por" for "pt") are resolved to their canonical code.
func Language(code locale.LanguageCode, loc string) (string, bool) {
	if name, ok := lookupLocale(languagesByLocale, code, loc); ok {
		return name, true
	}
	if l, ok := locale.ByLanguage(code); ok && l.Code != code {
		return lookupLocale(languagesByLocale, l.Code, loc)
	}
	return "", false
}

// Script returns the localized CLDR display name for the given ISO 15924 script code
// (e.g. "Cyrl" in "pt" -> "cirílico", "Hant" in "en" -> "Traditional") using BCP 47 fallback.
func Script(code locale.ScriptCode, loc string) (string, bool) {
	if name, ok := lookupLocale(scriptsByLocale, code, loc); ok {
		return name, true
	}
	norm := locale.ScriptCode(textfold.TitleCaseASCII(strings.TrimSpace(string(code))))
	if norm == code {
		return "", false
	}
	return lookupLocale(scriptsByLocale, norm, loc)
}

// NativeCountry returns the CLDR native endonym for a country in its preferred
// official language (e.g. "DE" -> "Deutschland", "GR" -> "Ελλάδα", "JP" -> "日本").
func NativeCountry(code choros.Alpha2) (string, bool) {
	if name, ok := nativeCountries[code]; ok {
		return name, true
	}
	norm := choros.Alpha2(textfold.UpperASCII(strings.TrimSpace(string(code))))
	if norm == code {
		return "", false
	}
	name, ok := nativeCountries[norm]
	return name, ok
}

// NativeLanguage returns the CLDR native endonym for an ISO 639 language code
// (e.g. "de" -> "Deutsch", "el" -> "Ελληνικά", "ja" -> "日本語"). ISO 639-2/3
// aliases such as "por" are resolved to their canonical code.
func NativeLanguage(code locale.LanguageCode) (string, bool) {
	if name, ok := nativeLanguages[code]; ok {
		return name, true
	}
	if l, ok := locale.ByLanguage(code); ok && l.Code != code {
		name, ok := nativeLanguages[l.Code]
		return name, ok
	}
	return "", false
}

// Tag formats a parsed BCP 47 locale.Tag into a localized display name in loc
// using CLDR language, script, and country/region names (e.g. "pt-BR" in "en"
// -> "Portuguese (Brazil)", "zh-Hant-TW" in "en" -> "Chinese (Traditional, Taiwan)").
// Variant subtags are omitted.
func Tag(tag locale.Tag, loc string) (string, bool) {
	base, ok := Language(tag.Language, loc)
	if !ok {
		return "", false
	}
	var qualifiers []string
	if tag.Script != "" {
		if sc, ok := Script(tag.Script, loc); ok {
			qualifiers = append(qualifiers, sc)
		} else {
			qualifiers = append(qualifiers, string(tag.Script))
		}
	}
	if tag.Region != "" {
		if cn, ok := Country(tag.Region, loc); ok {
			qualifiers = append(qualifiers, cn)
		} else {
			qualifiers = append(qualifiers, string(tag.Region))
		}
	} else if tag.RegionM49 != "" {
		if rn, ok := Region(tag.RegionM49, loc); ok {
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

func lookupByLocale[K comparable, T any](byLoc map[string]map[string]K, name, loc string, fetch func(K) (T, bool)) (T, bool) {
	var zero T
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		return zero, false
	}
	folded := textfold.Fold(key)
	if m, ok := byLoc[loc]; ok {
		if code, found := lookupReverse(m, key, folded); found {
			return fetch(code)
		}
	}
	for _, cand := range fallbackChain(loc) {
		if m, ok := byLoc[cand]; ok {
			if code, found := lookupReverse(m, key, folded); found {
				return fetch(code)
			}
		}
	}
	return zero, false
}

func lookupByAny[K comparable, T any](m map[string]K, name string, fetch func(K) (T, bool)) (T, bool) {
	var zero T
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		return zero, false
	}
	if code, found := lookupReverse(m, key, textfold.Fold(key)); found {
		return fetch(code)
	}
	return zero, false
}

// CountryByName looks up a choros.Country by its localized name, short name, or variant in the
// given BCP 47 locale (resolving via the fallback chain, case- and diacritic-insensitive).
func CountryByName(name, loc string) (choros.Country, bool) {
	return lookupByLocale(byLocaleName, name, loc, choros.ByAlpha2)
}

// CountryByAnyName looks up a choros.Country by its localized name across all supported locales
// or its CLDR native endonym (case- and diacritic-insensitive, Unicode-aware) in O(1) time.
func CountryByAnyName(name string) (choros.Country, bool) {
	return lookupByAny(byAnyName, name, choros.ByAlpha2)
}

type reverseIndex[K comparable] struct {
	byLocale map[string]map[string]K
	byAny    map[string]K
}

func newReverseIndex[K comparable]() reverseIndex[K] {
	return reverseIndex[K]{
		byLocale: make(map[string]map[string]K, len(supportedLocales)),
		byAny:    make(map[string]K),
	}
}

// nameKeys returns the lowercase and folded lookup keys for a display name.
func nameKeys(name string) []string {
	k := strings.ToLower(name)
	if folded := textfold.Fold(name); folded != "" && folded != k {
		return []string{k, folded}
	}
	return []string{k}
}

// indexEntries adds each non-empty name to locIdx and anyIdx. An existing key is
// replaced only when prefer reports the new code as the better match.
func indexEntries[K ~string](locIdx, anyIdx map[string]K, entries map[K]string, prefer func(candidate, existing K) bool) {
	codes := make([]K, 0, len(entries))
	for code := range entries {
		codes = append(codes, code)
	}
	slices.Sort(codes)
	insert := func(m map[string]K, k string, code K) {
		if existing, exists := m[k]; !exists || prefer(code, existing) {
			m[k] = code
		}
	}
	for _, code := range codes {
		name := entries[code]
		if name == "" {
			continue
		}
		for _, k := range nameKeys(name) {
			insert(locIdx, k, code)
			insert(anyIdx, k, code)
		}
	}
}

func buildReverseIndex[K ~string](
	table map[string]map[K]string,
	prefer func(candidate, existing K) bool,
) reverseIndex[K] {
	idx := newReverseIndex[K]()
	for _, loc := range supportedLocales {
		locIdx := make(map[string]K, len(table[loc])*2)
		indexEntries(locIdx, idx.byAny, table[loc], prefer)
		idx.byLocale[loc] = locIdx
	}
	return idx
}

var regionReverse = lazy.Value[reverseIndex[choros.RegionCode]]{Build: func() reverseIndex[choros.RegionCode] {
	return buildReverseIndex(regionsByLocale, func(candidate, existing choros.RegionCode) bool {
		return false
	})
}}

var groupReverse = lazy.Value[reverseIndex[group.Code]]{Build: func() reverseIndex[group.Code] {
	return buildReverseIndex(groupsByLocale, func(candidate, existing group.Code) bool {
		return false
	})
}}

var currencyReverse = lazy.Value[reverseIndex[currency.Code]]{Build: func() reverseIndex[currency.Code] {
	return buildReverseIndex(currenciesByLocale, func(candidate, existing currency.Code) bool {
		return len(currency.CountriesFor(candidate)) > 0 && len(currency.CountriesFor(existing)) == 0
	})
}}

var languageReverse = lazy.Value[reverseIndex[locale.LanguageCode]]{Build: func() reverseIndex[locale.LanguageCode] {
	return buildReverseIndex(languagesByLocale, func(candidate, existing locale.LanguageCode) bool {
		return len(candidate) < len(existing)
	})
}}

var scriptReverse = lazy.Value[reverseIndex[locale.ScriptCode]]{Build: func() reverseIndex[locale.ScriptCode] {
	return buildReverseIndex(scriptsByLocale, func(candidate, existing locale.ScriptCode) bool {
		return false
	})
}}

// buildTimezoneCityIndex indexes explicit CLDR exemplar cities first. Derived cities
// (see derivedCityName) fill in only where they cannot shadow an explicit name: not in
// the locale's fallback chain, and not already taken in the same index.
func buildTimezoneCityIndex() reverseIndex[timezone.ID] {
	prefer := func(candidate, existing timezone.ID) bool {
		_, candOK := timezone.ByID(candidate)
		_, existOK := timezone.ByID(existing)
		return candOK && !existOK
	}
	idx := newReverseIndex[timezone.ID]()
	explicit := make(map[string]map[string]timezone.ID, len(supportedLocales))
	for _, loc := range supportedLocales {
		locIdx := make(map[string]timezone.ID, len(timezoneCitiesByLocale[loc])*2)
		indexEntries(locIdx, idx.byAny, timezoneCitiesByLocale[loc], prefer)
		explicit[loc] = maps.Clone(locIdx)
		idx.byLocale[loc] = locIdx
	}

	zones := timezone.All()
	ids := make([]timezone.ID, 0, len(zones))
	for _, z := range zones {
		ids = append(ids, z.ID)
	}
	slices.Sort(ids)
	for _, loc := range supportedLocales {
		chain := fallbackChain(loc)
		locIdx := idx.byLocale[loc]
	nextZone:
		for _, id := range ids {
			for _, cand := range chain {
				if _, ok := timezoneCitiesByLocale[cand][id]; ok {
					continue nextZone
				}
			}
			name := derivedCityName(id)
			keys := nameKeys(name)
			for _, k := range keys {
				if _, taken := locIdx[k]; taken {
					continue nextZone
				}
				for _, cand := range chain {
					if _, claimed := explicit[cand][k]; claimed {
						continue nextZone
					}
				}
			}
			for _, k := range keys {
				locIdx[k] = id
				if _, exists := idx.byAny[k]; !exists {
					idx.byAny[k] = id
				}
			}
		}
	}
	return idx
}

var timezoneCityReverse = lazy.Value[reverseIndex[timezone.ID]]{Build: buildTimezoneCityIndex}

// RegionByName looks up a choros.Region by its localized CLDR display name in
// the given BCP 47 locale (resolving via the fallback chain, case- and diacritic-insensitive).
func RegionByName(name, loc string) (choros.Region, bool) {
	return lookupByLocale(regionReverse.Get().byLocale, name, loc, choros.RegionByCode)
}

// RegionByAnyName looks up a choros.Region by its localized CLDR display name
// across all supported locales (case- and diacritic-insensitive).
func RegionByAnyName(name string) (choros.Region, bool) {
	return lookupByAny(regionReverse.Get().byAny, name, choros.RegionByCode)
}

// GroupByName looks up a group.Group by its display name in the given BCP 47 locale
// (resolving via the fallback chain, case- and diacritic-insensitive). CLDR names cover
// EU, EZ and UN. English locales also match catalog names for other groups, such as
// "Group of Seven" for G7. Other locales do not match those.
func GroupByName(name, loc string) (group.Group, bool) {
	return lookupByLocale(groupReverse.Get().byLocale, name, loc, group.ByCode)
}

// GroupByAnyName looks up a group.Group by its display name across all supported
// locales (case- and diacritic-insensitive). CLDR names take precedence over the
// English catalog names used for groups without a CLDR entry.
func GroupByAnyName(name string) (group.Group, bool) {
	return lookupByAny(groupReverse.Get().byAny, name, group.ByCode)
}

// CurrencyByName looks up a currency.Currency by its localized CLDR display name in
// the given BCP 47 locale (resolving via the fallback chain, case- and diacritic-insensitive).
func CurrencyByName(name, loc string) (currency.Currency, bool) {
	return lookupByLocale(currencyReverse.Get().byLocale, name, loc, currency.ByCode)
}

// CurrencyByAnyName looks up a currency.Currency by its localized CLDR display name
// across all supported locales (case- and diacritic-insensitive).
func CurrencyByAnyName(name string) (currency.Currency, bool) {
	return lookupByAny(currencyReverse.Get().byAny, name, currency.ByCode)
}

// LanguageByName looks up a locale.Language by its localized CLDR display name in
// the given BCP 47 locale (resolving via the fallback chain, case- and diacritic-insensitive).
func LanguageByName(name, loc string) (locale.Language, bool) {
	return lookupByLocale(languageReverse.Get().byLocale, name, loc, locale.ByLanguage)
}

// LanguageByAnyName looks up a locale.Language by its localized CLDR display name
// across all supported locales (case- and diacritic-insensitive).
func LanguageByAnyName(name string) (locale.Language, bool) {
	return lookupByAny(languageReverse.Get().byAny, name, locale.ByLanguage)
}

// ScriptByName looks up a locale.Script by its localized CLDR display name in
// the given BCP 47 locale (resolving via the fallback chain, case- and diacritic-insensitive).
func ScriptByName(name, loc string) (locale.Script, bool) {
	return lookupByLocale(scriptReverse.Get().byLocale, name, loc, locale.ByScript)
}

// ScriptByAnyName looks up a locale.Script by its localized CLDR display name
// across all supported locales (case- and diacritic-insensitive).
func ScriptByAnyName(name string) (locale.Script, bool) {
	return lookupByAny(scriptReverse.Get().byAny, name, locale.ByScript)
}

// TimezoneCityByName looks up a timezone.Zone by its exemplar city name in the given
// BCP 47 locale (resolving via the fallback chain, case- and diacritic-insensitive).
// Explicit CLDR names win over names derived from the zone ID (see TimezoneCity).
func TimezoneCityByName(name, loc string) (timezone.Zone, bool) {
	return lookupByLocale(timezoneCityReverse.Get().byLocale, name, loc, timezone.ByID)
}

// TimezoneCityByAnyName looks up a timezone.Zone by its exemplar city name across all
// supported locales (case- and diacritic-insensitive). Explicit CLDR names take
// precedence over names derived from the zone ID.
func TimezoneCityByAnyName(name string) (timezone.Zone, bool) {
	return lookupByAny(timezoneCityReverse.Get().byAny, name, timezone.ByID)
}
