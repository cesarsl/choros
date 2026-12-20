// Package choros (from Greek chorography, the art of describing regions and territories)
// unifies major international country, territory, regional, calling code, and coordinate
// standards into a fast, zero-dependency, strongly-typed Go library.
//
// Country names (Name, OfficialName, and ByName) are English/ISO-canonical names plus
// selected common aliases, not localized per-locale translations.
//
// Widely used ISO 3166-1 user-assigned codes (such as "XK" for Kosovo) are included and
// explicitly marked with Country.UserAssigned == true (and Alpha2.IsUserAssigned). Use
// Official() or OfficialSeq() when strictly official ISO 3166-1 entries are required.
//
// Subpackages cover specialized domains with zero external dependencies:
//   - choros/address: Google libaddressinput postal address formats (native & Latin), subdivision zip prefixes, regexes, and rendering
//   - choros/currency: ISO 4217 currencies, minor units, symbols, and historical currencies
//   - choros/geo: land borders, landlocked topology, distances, bearings, and Nearest
//   - choros/group: geopolitical and economic blocs (EU, EZ, UN, EEA, Schengen, Mercosur, G7, ...)
//   - choros/holidays: holiday calendars, business days, coverage and sources
//   - choros/historic: ISO 3166-3 formerly used country codes and successors
//   - choros/locale: ISO 639 languages, ISO 15924 scripts (LTR/RTL), BCP 47, LikelySubtags, Accept-Language
//   - choros/names: Unicode CLDR localized country, region, group, currency (names & symbols), language, script, and timezone city names plus native endonyms across 24 locales
//   - choros/phone: Google libphonenumber E.164 parsing, validation, Type classification, national/international formatting, and dialing rules
//   - choros/preferences: CLDR regional defaults (units, clock, week, business days, date, calendar, numbering)
//   - choros/search: ranked multilingual lookup across countries, subdivisions, currencies, timezones, languages, scripts, and groups
//   - choros/subdivision: ISO 3166-2 subdivisions with hierarchy and diacritic-insensitive search
//   - choros/timezone: canonical IANA timezones, legacy aliases, CLDR Windows timezone mapping, instant conversion, UTC offsets, DST, and Nearest
//   - choros/travel: emergency numbers (libphonenumber), driving side, and electrical standards
package choros

//go:generate go run ./internal/gen -verify
