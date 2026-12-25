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
	"github.com/tabularium-orbis/choros/internal/namedata"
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
	chains := make(map[string][]string, len(namedata.SupportedLocales))
	for _, tag := range namedata.SupportedLocales {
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
// exact -> parentLocales.Get(exact) -> lang-Script -> lang-Region -> (zh-TW/HK/MO -> zh-Hant) -> lang.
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
			if canonical, ok := namedata.LocaleAliases.Get(lang); ok {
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
		if p, ok := namedata.ParentLocales.Get(full); ok {
			add(p)
		}
	}
	if script != "" {
		ls := lang + "-" + script
		add(ls)
		if p, ok := namedata.ParentLocales.Get(ls); ok {
			add(p)
		}
		if lang == "zh" && script == "Hans" {
			add("zh")
		}
	}
	if region != "" {
		lr := lang + "-" + region
		add(lr)
		if p, ok := namedata.ParentLocales.Get(lr); ok {
			add(p)
		}
		if lang == "zh" && script == "" && (region == "TW" || region == "HK" || region == "MO") {
			add("zh-Hant")
		}
	}
	if p, ok := namedata.ParentLocales.Get(lang); ok {
		add(p)
	}
	add(lang)
	return chain
}

// SupportedLocales returns a copy of the CLDR BCP 47 locale tags included in this package.
func SupportedLocales() []string {
	return slices.Clone(namedata.SupportedLocales)
}

func lookupLocale[K ~string, V any](t localeTable[K, V], key K, loc string) (V, bool) {
	if v, ok := t.Get(loc, key); ok {
		return v, true
	}
	for _, cand := range fallbackChain(loc) {
		if cand == loc {
			continue
		}
		if v, ok := t.Get(cand, key); ok {
			return v, true
		}
	}
	var zero V
	return zero, false
}

func toEntry(c countryName) Entry {
	e := Entry{Name: c.Name}
	if c.Alt != nil {
		e.Short, e.Variant = c.Alt.Short, c.Alt.Variant
	}
	return e
}

// CountryEntry returns the localized Entry (Name, Short, Variant) for the given
// country and BCP 47 locale tag, resolving script and region subtags via a BCP 47
// fallback chain (for example, "zh-Hant-TW" -> "zh-Hant" -> "zh", or "es-CO" -> "es").
func CountryEntry(code choros.Alpha2, loc string) (Entry, bool) {
	code = textfold.CodeOr(code, choros.Alpha2.IsValid)
	c, ok := lookupLocale(namedata.CountriesByLocale, code, loc)
	if !ok {
		return Entry{}, false
	}
	return toEntry(c), true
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
	return lookupLocale(namedata.RegionsByLocale, code, loc)
}

// Group returns the localized display name for a group code in the given BCP 47 locale
// using BCP 47 fallback. CLDR names cover EU, EZ and UN. Other groups use the catalog
// name in English locales (for example, "G7" -> "Group of Seven") and reviewed Wikidata
// labels in other locales. It returns false where no reviewed label exists.
func Group(code group.Code, loc string) (string, bool) {
	code = textfold.CodeOr(code, group.Code.IsValid)
	return lookupLocale(namedata.GroupsByLocale, code, loc)
}

// Currency returns the localized CLDR display name for the given ISO 4217 currency code
// (e.g. "BRL" in "pt" -> "Real brasileiro", "JPY" in "ja" -> "日本円") using BCP 47 fallback.
func Currency(code currency.Code, loc string) (string, bool) {
	if name, ok := lookupLocale(namedata.CurrenciesByLocale, code, loc); ok {
		return name, true
	}
	norm := textfold.Code(code)
	if norm == code {
		return "", false
	}
	return lookupLocale(namedata.CurrenciesByLocale, norm, loc)
}

// CurrencySymbol returns the localized CLDR symbol for the given ISO 4217 currency code
// (e.g. "USD" in "en" -> "$", "USD" in "pt" -> "US$", "JPY" in "pt" -> "JP¥") using BCP 47
// fallback. Returns false when CLDR defines no distinct symbol for the locale.
func CurrencySymbol(code currency.Code, loc string) (string, bool) {
	if sym, ok := lookupLocale(namedata.CurrencySymbolsByLocale, code, loc); ok {
		return sym, true
	}
	norm := textfold.Code(code)
	if norm == code {
		return "", false
	}
	return lookupLocale(namedata.CurrencySymbolsByLocale, norm, loc)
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
	if city, ok := lookupLocale(namedata.TimezoneCitiesByLocale, id, loc); ok {
		return city, true
	}
	canon, ok := timezone.Canonical(string(id))
	if !ok {
		return "", false
	}
	if canon != id {
		if city, ok := lookupLocale(namedata.TimezoneCitiesByLocale, canon, loc); ok {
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
	return slices.Contains(namedata.SupportedLocales, tag)
}

// Language returns the localized CLDR display name for the given ISO 639 language code
// (e.g. "pt" in "en" -> "Portuguese", "de" in "pt" -> "alemão") using BCP 47 fallback.
// ISO 639-2/3 aliases (such as "por" for "pt") are resolved to their canonical code.
func Language(code locale.LanguageCode, loc string) (string, bool) {
	if name, ok := lookupLocale(namedata.LanguagesByLocale, code, loc); ok {
		return name, true
	}
	if l, ok := locale.ByLanguage(code); ok && l.Code != code {
		return lookupLocale(namedata.LanguagesByLocale, l.Code, loc)
	}
	return "", false
}

// Script returns the localized CLDR display name for the given ISO 15924 script code
// (e.g. "Cyrl" in "pt" -> "cirílico", "Hant" in "en" -> "Traditional") using BCP 47 fallback.
func Script(code locale.ScriptCode, loc string) (string, bool) {
	if name, ok := lookupLocale(namedata.ScriptsByLocale, code, loc); ok {
		return name, true
	}
	norm := locale.ScriptCode(textfold.TitleCaseASCII(strings.TrimSpace(string(code))))
	if norm == code {
		return "", false
	}
	return lookupLocale(namedata.ScriptsByLocale, norm, loc)
}

// NativeCountry returns the CLDR native endonym for a country in its preferred
// official language (e.g. "DE" -> "Deutschland", "GR" -> "Ελλάδα", "JP" -> "日本").
func NativeCountry(code choros.Alpha2) (string, bool) {
	if name, ok := namedata.NativeCountries.Get(code); ok {
		return name, true
	}
	norm := textfold.Code(code)
	if norm == code {
		return "", false
	}
	return namedata.NativeCountries.Get(norm)
}

// NativeLanguage returns the CLDR native endonym for an ISO 639 language code
// (e.g. "de" -> "Deutsch", "el" -> "Ελληνικά", "ja" -> "日本語"). ISO 639-2/3
// aliases such as "por" are resolved to their canonical code.
func NativeLanguage(code locale.LanguageCode) (string, bool) {
	if name, ok := namedata.NativeLanguages.Get(code); ok {
		return name, true
	}
	if l, ok := locale.ByLanguage(code); ok && l.Code != code {
		return namedata.NativeLanguages.Get(l.Code)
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

func lookupByLocale[K ~string, T any, I localeGetter[K]](idx I, name, loc string, fetch func(K) (T, bool)) (T, bool) {
	var zero T
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		return zero, false
	}
	folded := textfold.Fold(key)
	find := func(loc string) (K, bool) {
		code, ok := idx.Get(loc, key)
		if !ok && folded != key {
			code, ok = idx.Get(loc, folded)
		}
		return code, ok
	}
	if code, ok := find(loc); ok {
		return fetch(code)
	}
	for _, cand := range fallbackChain(loc) {
		if code, ok := find(cand); ok {
			return fetch(code)
		}
	}
	return zero, false
}

func lookupByAny[K ~string, T any, I keyGetter[K]](idx I, name string, fetch func(K) (T, bool)) (T, bool) {
	var zero T
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		return zero, false
	}
	code, ok := idx.Get(key)
	if !ok {
		if folded := textfold.Fold(key); folded != key {
			code, ok = idx.Get(folded)
		}
	}
	if ok {
		return fetch(code)
	}
	return zero, false
}

// CountryByName looks up a choros.Country by its localized name, short name, or variant in the
// given BCP 47 locale (resolving via the fallback chain, case- and diacritic-insensitive).
func CountryByName(name, loc string) (choros.Country, bool) {
	return lookupByLocale(namedata.CountryByLocaleName, name, loc, choros.ByAlpha2)
}

// CountryByAnyName looks up a choros.Country by its localized name across all supported locales
// or its CLDR native endonym (case- and diacritic-insensitive, Unicode-aware).
func CountryByAnyName(name string) (choros.Country, bool) {
	return lookupByAny(namedata.CountryByAnyName, name, choros.ByAlpha2)
}

type reverseIndex[K ~string] struct {
	byLocale localeMap[K]
	byAny    keyMap[K]
}

func newReverseIndex[K ~string]() reverseIndex[K] {
	return reverseIndex[K]{
		byLocale: make(localeMap[K], len(namedata.SupportedLocales)),
		byAny:    make(keyMap[K]),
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
func indexEntries[K ~string](locIdx, anyIdx keyMap[K], entries table[K, string], prefer func(candidate, existing K) bool) {
	insert := func(m keyMap[K], k string, code K) {
		if existing, exists := m[k]; !exists || prefer(code, existing) {
			m[k] = code
		}
	}
	for _, e := range entries {
		if e.Value == "" {
			continue
		}
		for _, k := range nameKeys(e.Value) {
			insert(locIdx, k, e.Key)
			insert(anyIdx, k, e.Key)
		}
	}
}

func buildReverseIndex[K ~string](
	t localeTable[K, string],
	prefer func(candidate, existing K) bool,
) reverseIndex[K] {
	idx := newReverseIndex[K]()
	for _, loc := range namedata.SupportedLocales {
		entries := t.Rows(loc)
		locIdx := make(keyMap[K], len(entries)*2)
		indexEntries(locIdx, idx.byAny, entries, prefer)
		idx.byLocale[loc] = locIdx
	}
	return idx
}

var regionReverse = lazy.Value[reverseIndex[choros.RegionCode]]{Build: func() reverseIndex[choros.RegionCode] {
	return buildReverseIndex(namedata.RegionsByLocale, func(candidate, existing choros.RegionCode) bool {
		return false
	})
}}

var groupReverse = lazy.Value[reverseIndex[group.Code]]{Build: func() reverseIndex[group.Code] {
	return buildReverseIndex(namedata.GroupsByLocale, func(candidate, existing group.Code) bool {
		return false
	})
}}

var currencyReverse = lazy.Value[reverseIndex[currency.Code]]{Build: func() reverseIndex[currency.Code] {
	return buildReverseIndex(namedata.CurrenciesByLocale, func(candidate, existing currency.Code) bool {
		return len(currency.CountriesFor(candidate)) > 0 && len(currency.CountriesFor(existing)) == 0
	})
}}

var languageReverse = lazy.Value[reverseIndex[locale.LanguageCode]]{Build: func() reverseIndex[locale.LanguageCode] {
	return buildReverseIndex(namedata.LanguagesByLocale, func(candidate, existing locale.LanguageCode) bool {
		return len(candidate) < len(existing)
	})
}}

var scriptReverse = lazy.Value[reverseIndex[locale.ScriptCode]]{Build: func() reverseIndex[locale.ScriptCode] {
	return buildReverseIndex(namedata.ScriptsByLocale, func(candidate, existing locale.ScriptCode) bool {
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
	explicit := make(localeMap[timezone.ID], len(namedata.SupportedLocales))
	for _, loc := range namedata.SupportedLocales {
		cities := namedata.TimezoneCitiesByLocale.Rows(loc)
		locIdx := make(keyMap[timezone.ID], len(cities)*2)
		indexEntries(locIdx, idx.byAny, cities, prefer)
		explicit[loc] = maps.Clone(locIdx)
		idx.byLocale[loc] = locIdx
	}

	zones := timezone.All()
	ids := make([]timezone.ID, 0, len(zones))
	for _, z := range zones {
		ids = append(ids, z.ID)
	}
	slices.Sort(ids)
	for _, loc := range namedata.SupportedLocales {
		chain := fallbackChain(loc)
		locIdx := idx.byLocale[loc]
	nextZone:
		for _, id := range ids {
			for _, cand := range chain {
				if _, ok := namedata.TimezoneCitiesByLocale.Get(cand, id); ok {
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
// EU, EZ and UN. Other groups match their catalog name in English locales, such as
// "Group of Seven" for G7, and reviewed Wikidata labels in other locales.
func GroupByName(name, loc string) (group.Group, bool) {
	return lookupByLocale(groupReverse.Get().byLocale, name, loc, group.ByCode)
}

// GroupByAnyName looks up a group.Group by its display name across all supported
// locales (case- and diacritic-insensitive), including the English catalog names and
// Wikidata labels used for groups without a CLDR entry.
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
