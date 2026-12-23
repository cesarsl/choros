// Package choros provides offline lookups for countries, territories, regions
// and international calling codes. It uses only the Go standard library.
//
// Start with [ByAlpha2], [ByAlpha3] or [ByNumeric]. Numeric codes keep their
// leading zeros, so Brazil's code is "076". [ByName] accepts English catalog
// names, official names and selected aliases. Use the names subpackage for
// localized display names and search for ranked matches.
//
// The catalog includes user-assigned codes such as XK for Kosovo. Check
// [Country.UserAssigned] or [Alpha2.IsUserAssigned] to identify them.
// [Official] and [OfficialSeq] include only official ISO 3166-1 entries.
//
// [Country.GovernmentSites] returns a reviewed government website where one
// is recorded.
//
// # Subpackages
//
//   - choros/address: Google libaddressinput postal address formats (native & Latin), subdivision zip prefixes, regexes, and rendering
//   - choros/currency: ISO 4217 currencies, minor units, symbols, and historical currencies
//   - choros/geo: land borders, landlocked topology, distances, bearings, and Nearest
//   - choros/group: geopolitical and economic blocs (EU, EZ, UN, EEA, Schengen, Mercosur, G7, ...)
//   - choros/holidays: holiday calendars, business days, coverage and sources
//   - choros/historic: ISO 3166-3 formerly used country codes and successors
//   - choros/locale: ISO 639 languages, ISO 15924 scripts (LTR/RTL), BCP 47, LikelySubtags, Accept-Language
//   - choros/names: Unicode CLDR localized country, region, group, currency (names & symbols), language, script, and timezone city names plus native endonyms across 26 locales
//   - choros/phone: Google libphonenumber E.164 parsing, validation, Type classification, national/international formatting, and dialing rules
//   - choros/preferences: CLDR regional defaults (units, clock, week, business days, date, calendar, numbering)
//   - choros/search: ranked multilingual lookup across countries, subdivisions, currencies, timezones, languages, scripts, and groups
//   - choros/subdivision: ISO 3166-2 subdivisions with hierarchy and diacritic-insensitive search
//   - choros/timezone: canonical IANA timezones, legacy aliases, CLDR Windows timezone mapping, instant conversion, UTC offsets, DST, and Nearest
//   - choros/travel: emergency numbers (libphonenumber), driving side, electrical standards, plug details, socket fit and plug usage evidence
package choros

//go:generate go run ./internal/gen -verify
