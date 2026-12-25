# Changelog

All notable changes to `choros` are documented in this file.
This project uses CalVer tags (`v1.YYYYMMDD.N`).

## [Unreleased]

## [v1.20261225.0] - 2026-12-25

### Changed
- `locale`, `subdivision`, `holidays` English translations, and `names` locale alias/parent tables now use static sorted slices (`internal/table`), and `internal/textfold` uses a `switch`-based Latin folder instead of a package-level map. Startup allocations drop to 0 bytes for `locale` (from 446 KB) and `subdivision` (from 218 KB), with binaries 4–6% smaller; warm `subdivision.ByCode` lookups trade map hashing (~12 ns) for binary search (~56–61 ns, still 0 allocations).
- `search` index builders read populated CLDR tables directly via `internal/namedata` with slab-backed labels and zero-copy per-country subdivision subslices, cutting `search.Languages` cold-start latency by ~76% (41 ms to ~10 ms) and `search.Subdivisions` cold allocations by ~52%. Linker dead-code elimination for `names` consumers is preserved.
- Government website code generation (`sites_gen.go`) now runs in pure Go inside `internal/gen` via `go generate ./...` instead of a separate Python script.
- Holiday rule builders and upstream fetch sources in `internal/gen` are organized into regional files and declarative registries, and `phone` internal regex/format caches use type-safe `internal/regcache` and `internal/lazy.Map`.

### Fixed
- Guarded `parseDMS` against empty input panics and bounded `parsePossibleLengths` range expansion (including `math.MaxInt` wraparound) in `internal/gen`, backed by new generator parser fuzz targets.
- Fixed broken diff code fences, enabled `-race`, and added `check-latest: true` in the holiday refresh workflow; expanded fuzz failure log globs to include nested `internal/gen` corpora.

## [v1.20261223.2] - 2026-12-23

### Added
- `holidays.Between` and `Calendar.Between` list the holidays in a date range that can cross years. They return `ErrNoCoverage` when a required year is missing.
- `currency.CashIncrement` and `currency.RoundCash` apply CLDR cash rounding, such as 0.05 for CHF and 1 krona for SEK.
- `phone.ParseWithExtension` reads extensions and RFC 3966 `tel:` URIs, and `Number.RFC3966` writes them. `Parse` still rejects extensions.
- Holiday calendars for Cyprus (`CY`), from the Central Bank of Cyprus schedules, and Malta (`MT`), under Cap. 252, for 2026–2030.
- Holiday calendars for Switzerland (`CH`) and its 26 cantons for 2026–2030, from the SECO table of days treated like Sundays. The catalog now covers 40 countries and 105 subdivisions.

### Changed
- Holiday calendars are static sorted tables, so programs that import `holidays` no longer build them at startup. Startup allocations drop from 0.66 MB to 0.02 MB.
- Choros-authored code is now licensed under Apache-2.0 instead of MIT, with a `NOTICE` file. Releases up to `v1.20261223.1` remain available under MIT. Bundled data keeps its [upstream terms](docs/data-licenses.md).

### Fixed
- Documentation for `currency.Currency.MinorUnits` states that it follows CLDR, which can differ from ISO 4217. The values are unchanged.
- The data generator (`internal/gen`) accepts nested snapshot paths on Windows when it publishes a refresh.

## [v1.20261223.1] - 2026-12-23

### Changed
- `-fetch-holidays` retries timeouts and server errors. A failed source no longer blocks other countries: that country keeps its previous calendar and the command still exits with an error.
- `-fetch` and its partial variants retry timeouts and server errors too, so one brief failure no longer cancels the monthly data refresh. CLDR locale files download in parallel, which cuts a full refresh from about 90 to 11 seconds.
- `address.ValidatePostalCode`, `ValidateSubdivisionPostalCode` and `Validate` accept lowercase letters, such as `sw1a 1aa`.
- `-check-holiday-notices` also searches Brazil's official gazette for the next holiday ordinance.

### Fixed
- `group.OPEC` no longer includes the United Arab Emirates, which [left on 1 May 2026](https://www.eia.gov/todayinenergy/detail.php?id=67804).
- `group.SEPA` includes Serbia, [added in May 2025](https://www.europeanpaymentscouncil.eu/news-insights/news/inclusion-serbia-sepa-payment-schemes-geographical-scope).
- Name lookups and search keep vowel signs in Hindi, Tamil and other Indic and Southeast Asian scripts. `search.Countries("टोंगा")` now finds Tonga before Togo.

## [v1.20261223.0] - 2026-12-23

### Added
- `holidays.HolidayOn` and `Calendar.HolidayOn` return the calendar entry for a date's local day, including optional days. `IsHoliday` still reports only non-optional holidays.
- `names.Group`, `GroupByName` and `GroupByAnyName` cover the 21 groups that CLDR does not name. English locales use the catalog name, such as "Group of Seven" for `G7`. The 24 non-English locales use 399 reviewed Wikidata labels, and es-419 falls back to es. Gaps return false or fall back along the BCP 47 chain. CLDR names still take precedence for EU, EZ and UN. `search.Groups` also finds the localized labels.
- `timezone.ByCountry("XK")` returns Europe/Belgrade for Kosovo. zone1970.tab omits XK, so the generator adds it as a documented supplement.

### Changed
- Name catalogs are static sorted tables, so programs no longer rebuild them at startup. Startup allocations for `names.Country` drop from 1.11 MB to 0.05 MB, and for `search.Timezones` from 1.47 MB to 0.07 MB. Single name lookups take about 50 ns longer, and the first `search.Languages` query takes about 42 ms instead of 35 ms.
- `search.Groups` uses labels prepared by the generator, so its first query no longer builds an index. That query allocates 608 bytes instead of 34 KB.

### Fixed
- `names.TimezoneCity` returns a city for catalog zones whose CLDR exemplar city is omitted, such as Vienna, Sydney and Toronto, in every bundled locale. The city comes from the zone ID, and reverse lookups find it. Explicit CLDR names still take precedence.
- `timezone.ID` text, JSON and SQL decoding wrap `timezone.ErrUnknownZone` for unknown zones, without repeating the "timezone:" prefix. The receiver is left unchanged.

## [v1.20261222.0] - 2026-12-22

### Added
- `travel.PlugUsages` reports country-specific plug standards and requirements with their scope, source and review date. Unverified entries return `PlugUnknown`, while `PlugLegacy` identifies older installations covered by a transition rule.
- Added an offline Wikidata plug comparison and expanded plug usage evidence to 299 country/type pairs across 151 destinations.
- Added Peru's Type L plug family from national statistics institute guidance.
- `travel.PlugDetails` describes types A–O with pin counts, grounding and nominal current ratings for common variants.
- `travel.ElectricalSupplies` returns voltage and frequency pairs. `travel.SocketDetails` describes physical fit and `travel.PlugDescription` supports English, Portuguese and Spanish.
- `Country.GovernmentSites` returns a reviewed government website for 236 countries and territories, with its Wikidata identifier. `Website.Languages` lists recorded language variants. See [scope and exclusions](docs/government-sites.md).
- Brazil (`BR` and all 27 `BR-*` states) now covers 2027 with calculated national holidays from Leis 662/1949, 6.802/1980 and 14.759/2023, marked `Calculated` (Good Friday follows the MGI federal listing). Optional days are absent for 2027 until the MGI ordinance is published.

### Fixed
- Holiday sources for Finland and South Africa point to pages that load: the Helsinki University Almanac flag-days page and the gov.za Public Holidays Act page. The former URLs returned 404.
- Updated household plug types for Saint Kitts and Nevis, Oman, Qatar, Rwanda, Vietnam, South Africa and the Maldives (Type M added) in both country and plug lookups. See the [mapping review](docs/travel-plugs.md#country-mapping-review).

## [v1.20261221.2] - 2026-12-21

### Added
- Malay (`ms`) and Tamil (`ta`) display names, reverse lookups and ranked search bring the CLDR catalog to 26 locales.
- Singapore (`SG`) public holidays for 2026–2027, including observed Mondays for a Sunday rest day. The catalog now covers 37 countries and 79 subdivisions.
- Daily holiday checks flag new schedules from Brazil, Germany, Singapore and Spain for review.

### Fixed
- Code lookups and text, JSON and SQL decoders reject non-ASCII lookalikes that Unicode case conversion previously mapped to valid identifiers. Applications relying on inputs such as `uſ` for `US` should send the ASCII code.

### Performance
- CI checks consumer binary size and allocations against the first parent. The report includes first and repeated calls for nearest-country lookup, localized language aliases and business-day addition.

## [v1.20261221.1] - 2026-12-21

### Fixed
- `preferences.AddBusinessDays` and same-zone `BusinessDaysBetween` skip whole dates lost in time zone changes.
- Localized name lookups resolve three-letter language aliases and ignore extensions and private-use subtags when choosing a script or region.
- `locale.ParseBCP47` rejects non-ASCII primary language subtags before Unicode case mapping can turn them into valid codes.

### Performance
- `geo.Nearest` caches reference coordinates and copies only the winning country on subsequent calls.

## [v1.20261221.0] - 2026-12-21

### Changed
- The generator pins upstream Git revisions by default and preserves source provenance across partial refreshes.
- Automated refreshes sign commits and dispatch CI on update branches. The standards workflow skips changes that only update the retrieval timestamp.
- CI checks for at least 85% generator statement coverage and compares consumer performance.

### Fixed
- The generator stages snapshots, the manifest and generated code together. It rolls back failed updates and recovers interrupted updates on the next run.
- A failed CLDR refresh preserves existing endonyms.

## [v1.20261220.8] - 2026-12-20

### Fixed
- `phone.Parse`, `ValidateNational`, and `FormatE164` apply national-prefix parsing rules from the bundled phone metadata, including Argentina mobile and Belarus trunk-prefix formats.

## [v1.20261220.7] - 2026-12-20

### Fixed
- `ByRegion` includes descendants of World (001), Sub-Saharan Africa (202) and Latin America and the Caribbean (419), with each country listed once.
- `ByLanguage` and `locale.MatchAcceptLanguage` recognize ISO 639 aliases, including exclusions. Negotiation preserves the supported tag spelling.
- `phone.Parse` can resolve dial strings for another territory with the same calling code when a number type matches. `FormatInternational` checks the full E.164 digit count.
- Language tags reject repeated variants. Language negotiation skips entries with malformed weights.
- `geo.Nearest` and `timezone.Nearest` return zero values for nonfinite or out-of-range coordinates.

### Added
- Advisory public API comparisons in CI for both supported Go toolchains, plus a runnable consumer audit.

## [v1.20261220.6] - 2026-12-20

### Performance
- Search skips labels that cannot match the query, preserving ranking and typo handling. Warm language and timezone searches took 83% and 89% less time on the measured inputs. Search indexes retain additional memory for character masks.
- The names package reuses fallback chains for the 24 supported locales. Other tags are resolved on demand.
- Go can now omit unused search and reverse lookup indexes. The measured country search executable shrank from 6.11 MB to 2.73 MB.

### Added
- Reproducible consumer measurements and automatic performance comparisons in the Go 1.27 CI summary.

## [v1.20261220.5] - 2026-12-20

### Added
- Added `make coverage`, `make fuzz` and separate CI coverage checks for public packages and the generator.
- Added a shorter README quick start, a package guide and coverage notes. The full example remains available in the expandable tour.

### Fixed
- `phone.Parse` prefers a valid international dialing prefix when a domestic pattern also matches. Parsing, E.164 formatting and international dialing now check the total digit count including the calling code.
- `locale.MatchAcceptLanguage` honors more specific positive language ranges when a broader range has zero quality. Explicit requests and exclusions also work for `und`.
- `timezone.ID` accepts `UTC` and `Etc/UTC` during validation and decoding, including the result of `timezone.FromWindows("UTC")`.

## [v1.20261220.4] - 2026-12-20

### Added
- `timezone.FromWindows(name, territory...)` and `timezone.ToWindows(id)` backed by pinned CLDR `windowsZones.json`.
- Statutory holiday calendars (2026–2030) for Bulgaria (`BG`, Labour Code Art. 154 including Art. 154(2) substitute rule), Estonia (`EE`), Greece (`GR`, Law 4808/2021 Art. 60), Croatia (`HR`, NN 110/2019), Lithuania (`LT`, Labour Code Art. 123), Luxembourg (`LU`, Art. L.232-2), Latvia (`LV`, including May 4 / Nov 18 Monday shift), Slovenia (`SI`, ZPDPD), and Slovakia (`SK`, Act No. 241/1993 Coll. including 2026 consolidation adjustments), bringing coverage to 36 countries and 79 subdivisions.
- `search.Languages`, `search.Scripts`, and `search.Groups` ranked multilingual lookups.
- Runnable `Example*` tests for `phone.Parse`/`FormatE164`, `names.TimezoneCityByName`/`FormatMinor`, `currency.FormatMinorWithSymbol`, `timezone.FromWindows`, and `search.Languages`/`Scripts`/`Groups`, plus `FuzzParse`, cross-package round-trip checks in `internal/consistency`, and codec/iterator coverage tests in root, `group`, `subdivision`, and `travel`.

### Changed
- Normalized `internal/gen/data/cldr_timezone_cities.json` (and `names/data_gen.go`) deterministically via the sorted `extractExemplarCities` pass.

## [v1.20261220.3] - 2026-12-20

### Added
- `phone.Parse(raw, defaultCountry)` for parsing E.164, international-dialing-prefix (IDD), and domestic national numbers (with shared calling-code disambiguation).
- `phone.FormatE164(country, national)` for validating and formatting national numbers to canonical E.164.
- `names.TimezoneCityByName` and `names.TimezoneCityByAnyName` reverse lookups across all 24 CLDR locales.
- `currency.FormatMinorWithSymbol` and `names.FormatMinor` for formatting minor units with a custom or CLDR localized currency symbol.
- Statutory holiday calendars (2026–2030) for Colombia (`CO`, Ley 51 de 1983 and Ley 2578 de 2026), Czech Republic (`CZ`, Act No. 245/2000 Coll.), Hungary (`HU`, Act I of 2012 § 102(1) including Act LXXII of 2026 Dec 24), Romania (`RO`, Labour Code Art. 139 with Orthodox Easter), and South Africa (`ZA`, Public Holidays Act 36 of 1994 with Sunday-to-Monday rule).
- Generator end-to-end and manifest verification tests in `internal/gen`.

### Fixed
- Made `extractExemplarCities` in `internal/gen` sort map keys deterministically so repeated `-fetch` runs do not churn `cldr_timezone_cities.json`.

### Changed
- Pinned upstream commit SHAs in `internal/gen/fetch.go` and `internal/gen/data/MANIFEST.json` (adding `tz_ref` / `-tz-ref`), while keeping `.github/workflows/update-data.yml` tracking `main`/`master`.
- Updated `README.md` holiday coverage table and statutory calendar list (including `CL`, `DK`, `FI`, `IE`, `NO`, `PL`, `SE`, and the five newly added calendars).
- Updated `phone.ErrInvalidNumber` message to `"phone: invalid phone number"` since `Parse` accepts national and IDD inputs in addition to E.164.

## [v1.20261220.2] - 2026-12-20

API consistency audit, E.164 calling code unification, typed enums, case-insensitive timezones, and bug fixes.

### Breaking Changes & Migration Guide
- **`choros.Nearest` removed** — use `geo.Nearest(coords)`.
- **`geo.IsIsland` removed** — replaced with `geo.HasLandBorders(country)` (note polarity: `!geo.HasLandBorders(c)` tests borderlessness without implying island geography).
- **`holidays.BySubdivision` removed** — use `holidays.ForSubdivision(region).Holidays(year)`.
- **`preferences.Preferences.PostalCodePattern` removed** — use `address.ByCountry(country).PostalCodePattern`.
- **`choros.ByPhoneNumber`** — capped prefix matching at 3 digits (ITU-T E.164 calling codes are 1–3 digits).
- **`holidays.Calendar.BusinessDaysBetween`** — now verifies calendar coverage for `start`'s year even when `start` and `end` fall on the same civil date.

### Added
- `names.RegionByName`, `names.RegionByAnyName`, `names.GroupByName`, and `names.GroupByAnyName`.
- `geo.HasLandBorders`, `group.ByCategory`, `address.SubdivisionFormat.Country`, and typed enums across `group`, `preferences`, and `travel`.

### Fixed
- Dialing, formatting, zero-coordinate handling, overflow, and `regcache` bugs across `phone`, `geo`, `preferences`, and `internal/regcache`.
- Case-insensitive timezone lookups and search ranking alignment across `locale`, `names`, `timezone`, `subdivision`, and `search`.

## [v1.20261220.1] - 2026-12-20
- Added `phone.Type` classification and `FormatNational`/`FormatInternational`, `address.BySubdivision`, and Latin subdivision search.

## [v1.20261220.0] - 2026-12-20
- Added `libaddressinput` subdivision postal metadata and `lfmt`, 7 statutory holiday calendars (`CL`, `DK`, `FI`, `IE`, `NO`, `PL`, `SE`), and CLDR timezone exemplar cities and localized currency symbols.

## [v1.20261219.5] - 2026-12-19
- Refined API symmetry, JSON round-tripping, validation, and sentinel errors.

## [v1.20261219.4] - 2026-12-19
- Aligned `holidays.Sources`, `timezone.Convert(id, t)`, `names.CountryByName`/`CountryByAnyName`, removed `Of` aliases, and expanded cross-package consistency tests.

## [v1.20261219.3] - 2026-12-19
- Added `AT`, `BE`, `IT`, `MX`, `NL`, and `NZ` statutory holiday calendars, CLDR script names and native endonyms, `names.Tag`, `locale.Tag.IsRTL`/`LikelyScript`, and expanded benchmarks and fuzz targets.

## [v1.20261219.2] - 2026-12-19
- Added `JP`, `ES` (national + 19 regions), and `CA` (federal + 13 provinces/territories) holiday calendars, CLDR localized currency/language names, and `search.Subdivisions`/`Currencies`/`Timezones`.
- Removed `choros/finance` to keep scope focused on geographic and regional standards.

## [v1.20261219.1] - 2026-12-19
- Added `holidays.Calendar`, all 16 `DE-*` *Länder* and 27 `BR-*` state holiday calendars, address UTF-8 rendering fixes, uniform case-insensitive lookups, and API cleanup.

## [v1.20261219.0] - 2026-12-19
- Added `choros/holidays`, `choros/search`, timezone conversion, business-day arithmetic, `address.Validate`, CLDR currency patterns, and `phone.ParseE164Candidates`.
