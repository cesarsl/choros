<p align="center">
  <a href="https://github.com/tabularium-orbis">
    <img src="https://raw.githubusercontent.com/tabularium-orbis/.github/main/brand/tabularium-orbis.svg" width="80" alt="Tabularium Orbis">
  </a>
</p>

<h1 align="center">Choros for Go</h1>

[![Go Reference](https://pkg.go.dev/badge/github.com/tabularium-orbis/choros.svg)](https://pkg.go.dev/github.com/tabularium-orbis/choros)
[![CI](https://github.com/tabularium-orbis/choros/actions/workflows/ci.yml/badge.svg)](https://github.com/tabularium-orbis/choros/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/go-1.24%2B-00ADD8.svg)](https://go.dev/)
[![License: Apache 2.0](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![Zero Dependencies](https://img.shields.io/badge/dependencies-0-brightgreen.svg)](#)

**choros** is a zero-dependency Go library for country and regional data. Look up a country by code, search localized names, format money and phone numbers, or calculate business days. The catalogs ship with the module and work offline.

## Installation

Requires Go 1.24 or later.

```bash
go get github.com/tabularium-orbis/choros
```

## Quick Start

```go
package main

import (
	"fmt"

	"github.com/tabularium-orbis/choros"
)

func main() {
	country, ok := choros.ByAlpha2(choros.BR)
	if ok {
		fmt.Println(country.Name, country.Alpha2.Flag()) // Brazil 🇧🇷
	}
}
```

## Choose a package

| Task | Start with | Data source or standard |
|---|---|---|
| Look up countries, subdivisions or former codes | [choros](example_test.go), [subdivision](subdivision), [historic](historic) | ISO 3166, UN M.49 |
| [Search across catalogs](#ranked-search) or translate names | [search](search), [names](names) | CLDR names in 26 locales |
| Negotiate languages and choose regional defaults | [locale](locale), [preferences](preferences) | BCP 47, ISO 639, ISO 15924, CLDR |
| [Validate and format](#validation-and-formatting) amounts, phone numbers or addresses | [currency](currency), [phone](phone), [address](address) | ISO 4217, CLDR, libphonenumber, libaddressinput |
| [Count working days](#business-days-and-timezones) or convert instants | [holidays](holidays), [timezone](timezone) | Published and calculated calendars, IANA, CLDR |
| Explore borders, distances, group membership and travel information | [geo](geo), [group](group), [travel](travel) | Coordinates, CLDR groups, country data and plug types |

### Coverage and updates

Each release includes a snapshot. The [manifest](internal/gen/data/MANIFEST.json) records upstream revisions and checksums. The [monthly standards workflow](.github/workflows/update-data.yml) and [holiday workflow](.github/workflows/update-holidays.yml) propose updates separately. See the [provenance audit](docs/data-provenance-audit.md) for source and verification details. Upgrade the module to pick up accepted changes.

Choros-authored code is licensed under [Apache-2.0](LICENSE). Releases up to `v1.20261223.1` remain available under MIT. Bundled data has separate upstream terms and attribution requirements; see [data licenses and attribution](docs/data-licenses.md).

An experimental, standalone Rust package is available in the [Choros Rust repository](https://github.com/tabularium-orbis/choros-rs).

- [Holiday coverage](#holiday-coverage) varies by year across 46 countries and 113 subdivisions. Use `Calendar.HasCoverage(year)` before interpreting a missing holiday.
- For localized names, check `names.SupportedLocales()`. More specific tags can fall back to a parent locale.
- Timezone identifiers come from the bundled catalog. Conversion rules come from Go's `time.LoadLocation`.

<details>
<summary>Runnable tour of all packages</summary>

```go
package main

import (
	"fmt"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/address"
	"github.com/tabularium-orbis/choros/currency"
	"github.com/tabularium-orbis/choros/geo"
	"github.com/tabularium-orbis/choros/group"
	"github.com/tabularium-orbis/choros/historic"
	"github.com/tabularium-orbis/choros/holidays"
	"github.com/tabularium-orbis/choros/locale"
	"github.com/tabularium-orbis/choros/names"
	"github.com/tabularium-orbis/choros/phone"
	"github.com/tabularium-orbis/choros/preferences"
	"github.com/tabularium-orbis/choros/search"
	"github.com/tabularium-orbis/choros/subdivision"
	"github.com/tabularium-orbis/choros/timezone"
	"github.com/tabularium-orbis/choros/travel"
)

func main() {
	// Country lookups return independent copies.
	br, ok := choros.ByAlpha2("BR")
	if ok {
		fmt.Printf("%s %s (%s, numeric=%s, calling=+%s)\n",
			br.Alpha2.Flag(), br.Name, br.Alpha3, br.Numeric, br.CallingCodes[0])
	}

	// Numeric codes preserve leading zeros
	alsoBR, _ := choros.ByNumeric("076")
	fmt.Println(alsoBR.Alpha2) // BR

	// ByPhoneNumber matches a calling code without validating the national number.
	matches, cc, _ := choros.ByPhoneNumber("+55 11 99999-9999")
	fmt.Printf("+%s -> %s\n", cc, matches[0].Alpha2) // +55 -> BR

	// Shared calling codes can have several plausible territories.
	candidates, _ := phone.ParseE164Candidates("+61 412 345 678")
	for _, n := range candidates {
		fmt.Println(n.Country) // AU, CC, CX
	}

	if results := search.Countries("Brazli"); len(results) > 0 {
		fmt.Println(results[0].Alpha2) // BR
	}

	// Subdivisions (diacritic-insensitive search + parent/child hierarchy)
	sp, _ := subdivision.ByName("BR", "Sao Paulo")
	fmt.Printf("Subdivision: %s (%s)\n", sp.Code, sp.Name) // BR-SP (São Paulo)

	// Currencies
	brl, _ := currency.ByCode("BRL")
	fmt.Printf("%s (%s, minor units=%d)\n", brl.Name, brl.Symbol, brl.MinorUnits)

	amount, _ := currency.FormatMinor(123456789, currency.INR, choros.IN)
	fmt.Println(amount) // ₹12,34,567.89

	// Minimize a BCP 47 tag using CLDR likely subtags.
	tag, _ := locale.ParseBCP47("pt-Latn-BR")
	fmt.Printf("tag=%s minimized=%s\n", tag, tag.Minimize()) // pt-Latn-BR, pt

	// Localized names with CLDR parentLocales fallback
	sa, _ := names.Country("SA", "es-CO")
	fmt.Println(sa) // Arabia Saudita
	malay, _ := names.Country("SG", "ms-SG")
	tamil, _ := names.Country("SG", "ta-SG")
	fmt.Println(malay, tamil) // Singapura சிங்கப்பூர்

	// Geopolitical & economic groupings
	fmt.Printf("DE in EU=%v, CH in Schengen=%v, BR in Mercosur=%v\n",
		group.IsMember("DE", "EU"), group.IsMember("CH", "SCHENGEN"), group.IsMember("BR", "MERCOSUR"))

	// Geography & land borders
	fmt.Printf("US neighbors=%v CH landlocked=%v\n", geo.Neighbors("US"), geo.IsLandlocked("CH"))

	// Regional preferences & structured postal address validation
	prefs, _ := preferences.ByCountry(choros.BR)
	fmt.Printf("BR: lang=%s units=%s dec=%q cal=%s zipValid=%v\n",
		prefs.PreferredLanguage, prefs.MeasurementSystem, prefs.DecimalSeparator,
		prefs.Calendar, address.ValidatePostalCode(choros.BR, "01310-100"))

	issues := address.Validate(choros.BR, address.Input{
		StreetLines: []string{"Av. Paulista, 1000"}, City: "São Paulo", State: "SP",
	})
	for _, issue := range issues {
		fmt.Println(issue.Field, issue.Code) // Z missing_required
	}

	// Compare weekend-only and holiday-aware calculations for Christmas.
	start := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)
	weekendOnly := preferences.AddBusinessDays(choros.BR, start, 1)
	fmt.Println(weekendOnly.Format(time.DateOnly)) // 2026-12-25
	next, err := holidays.AddBusinessDays(choros.BR, start, 1)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(next.Format(time.DateOnly)) // 2026-12-28
	}

	// Travel, emergency numbers & electrical standards
	tr, _ := travel.ByCountry("BR")
	fmt.Printf("BR travel: drive=%s %dV/%dHz plugs=%v emergency=%v\n",
		tr.DrivingSide, tr.Voltage, tr.Frequency, tr.PlugTypes, tr.EmergencyNumbers)

	// IANA timezones (with legacy alias resolution)
	tz, _ := timezone.Resolve("Asia/Calcutta")
	fmt.Printf("Resolved timezone: %s\n", tz.ID) // Asia/Kolkata

	friday := time.Date(2024, 3, 8, 15, 0, 0, 0, time.UTC)
	monday := preferences.AddBusinessDays(choros.US, friday, 1)
	fmt.Println(preferences.BusinessDaysBetween(choros.US, friday, monday)) // 1
	local, err := timezone.Convert("US/Eastern", monday)
	if err == nil {
		fmt.Println(local.Format(time.RFC3339)) // 2024-03-11T11:00:00-04:00
	}

	// Historic ISO 3166-3 codes
	su, _ := historic.ByCode("SUHH")
	fmt.Printf("%s (%s) -> %v\n", su.Name, su.Withdrawn, su.Successors)
}
```

</details>

<details>
<summary>Detailed standards and API reference</summary>

## Standards Covered

- **ISO 3166-1**: Country & territory codes (`Alpha2`, `Alpha3`, `Numeric` with preserved leading zeros, typed constants like `choros.BR`/`choros.US`), demonyms (`Demonym`/`ByDemonym`), IANA ccTLDs (`TLD`/`ByTLD`), IOC (`IOCCode`/`ByIOC`), FIFA (`FIFACode`/`ByFIFA`), Vienna Convention vehicle oval codes (`VehicleCode`/`ByVehicleCode`), plus user-assigned codes such as `XK` (Kosovo) flagged with `Country.UserAssigned == true`
- **[Government websites](docs/government-sites.md)**: One reviewed URL for each of 236 countries and territories, with Wikidata IDs and partial language metadata (`Country.GovernmentSites`)
- **ISO 3166-2**: Country subdivisions with parent/child hierarchy (`TopLevel`, `Children`, `ByCategory`) and diacritic-insensitive search (`choros/subdivision`)
- **ISO 3166-3**: Formerly used country codes (`choros/historic`)
- **ISO 4217**: Currencies, numeric codes, symbols, minor units, typed constants (`currency.USD`, `currency.BRL`), CLDR minor-unit formatting (`FormatMinor`), and historical currencies per country (`HistoricalByCountry`) (`choros/currency`)
- **ISO 639-1 / 639-2 / 639-3 & ISO 15924**: Languages (with typed `LanguageScope`/`LanguageType`), per-country speaker shares & official status (`SpokenIn`, `OfficialIn`), scripts with `LTR`/`RTL` text direction & typed constants (`locale.ScriptLatn`), BCP 47 parsing & `Tag.IsValid`, `LikelyScript`/`Tag.IsRTL`, UTS #35 `Maximize`/`Minimize` via CLDR `likelySubtags`, and HTTP `Accept-Language` negotiation (`choros/locale`)
- **UN M.49**: Regional & continental codes (`RegionCode`)
- **ITU-T E.164 & Dialing Rules**: International calling codes (`CallingCode`, `ByCallingCode`, longest-prefix `ByPhoneNumber`), flag emojis (`Alpha2.Flag`), plus lightweight E.164 parsing/validation (`ParseE164`, `ParseE164Candidates`, `ValidateE164`), number-type classification (`Classify`, `Number.Type`: `Mobile`, `FixedLine`, `TollFree`, `VoIP`, etc.), domestic/international formatting (`FormatNational`, `FormatInternational`), and dialing rules (`FormatDialing`) from Google `libphonenumber` (`choros/phone`)
- **ISO 6709 & Geographic Topology**: Capital/centroid coordinates with Haversine `DistanceKm`/`DistanceMiles`/`Bearing` and `Nearest`, plus land borders (`Neighbors`, `SharesBorder`, `HasLandBorders`) and `IsLandlocked` (`choros/geo`)
- **IANA Time Zone Database**: Canonical timezones linked to countries and coordinates, case-insensitive lookup & legacy IANA `backward` alias resolution (`Canonical`, `Resolve`, `Aliases`), CLDR Windows ↔ IANA mapping (`FromWindows`, `ToWindows`), instant conversion (`Convert`, `OffsetAt`, `IsDST`), and `Nearest` lookup (`choros/timezone`)
- **Geopolitical & Economic Groupings**: `EU`, `EZ` (Eurozone), `UN` (from CLDR `territoryContainment`), plus `EEA`, `EFTA`, `SCHENGEN`, `SEPA`, `MERCOSUR`, `USMCA`, `ASEAN`, `G7`, `G20`, `OECD`, `NATO`, `BRICS`, `COMMONWEALTH`, and more with typed constants (`group.EU`, `group.SCHENGEN`) and `ByCategory` (`group.CategoryEconomic`, `group.CategoryRegional`) (`choros/group`)
- **Structured Postal Address Metadata**: Country-level address format templates (native & Latin `lfmt`), required/uppercase fields, postal code regexes/examples, subdivision postal metadata & prefix validation (`Subdivisions`, `ValidateSubdivisionPostalCode`), localized field types (`ZIP`/`CEP`/`Postcode`, `State`/`Province`/`Prefecture`), field validation (`Validate`, including `IssuePostalCodeStateMismatch`), and `Render`/`RenderLatin` from Google `libaddressinput` (`choros/address`)
- **Unicode CLDR Localized Names & Endonyms**: Per-locale country, UN M.49 region (`Region`), group names (`Group`, with English catalog names for groups CLDR omits in English locales and 399 reviewed Wikidata labels for those groups in other locales), ISO 4217 currency (`Currency`, `CurrencySymbol`), ISO 639 language (`Language`), ISO 15924 script (`Script`), IANA timezone exemplar city (`TimezoneCity`, which derives the city from the zone ID when CLDR omits it, e.g. `Europe/Vienna` → `Vienna`), and BCP 47 `Tag` display names, native endonyms (`NativeCountry`, `NativeLanguage`), plus case-/diacritic-insensitive reverse lookups across 26 CLDR locales (22 base languages + `en-GB`, `es-419`, `pt-PT`, `zh-Hant`) with BCP 47 fallback (`choros/names`)
- **Unicode CLDR Regional Preferences**: Default preferred language, measurement system, temperature unit, paper size, number separators, typed default calendar (`CalendarGregorian`, `CalendarBuddhist`, `CalendarPersian`), typed default numbering system (`NumberingLatin`, `NumberingArabic`, `NumberingArabicExt`, etc.), date order/format (`DMY`/`MDY`/`YMD`), clock hour cycle (12h/24h), first day of week, weekend days, and business-day helpers (`IsWeekend`, `IsBusinessDay`, `NextBusinessDay`, `AddBusinessDays`, `BusinessDaysBetween`) (`choros/preferences`)
- **Public holidays**: Published and calculated calendars for 46 countries (`AR`, `AT`, `AU`, `BE`, `BG`, `BR`, `CA`, `CH`, `CL`, `CO`, `CY`, `CZ`, `DE`, `DK`, `EE`, `ES`, `FI`, `FR`, `GB`, `GR`, `HR`, `HU`, `ID`, `IE`, `IT`, `JP`, `KR`, `LT`, `LU`, `LV`, `MT`, `MX`, `NL`, `NO`, `NZ`, `PL`, `PT`, `RO`, `SE`, `SG`, `SI`, `SK`, `TR`, `TW`, `US`, `ZA`) and 113 subdivisions (all 8 `AU-*` states/territories, all 27 `BR-*` UFs, all 13 `CA-*` provinces/territories, all 26 `CH-*` cantons, all 16 `DE-*` *Länder*, all 19 `ES-*` autonomous communities/cities, and all 4 `GB-*` divisions), with national and regional `Calendar` business-day arithmetic and source URLs (`choros/holidays`).
- **Ranked search**: Multilingual, typo-tolerant lookup across countries (`Countries`), ISO 3166-2 subdivisions (`Subdivisions`), ISO 4217 currencies (`Currencies`), IANA timezones (`Timezones`), ISO 639 languages (`Languages`), ISO 15924 scripts (`Scripts`), and geopolitical groups (`Groups`) (`choros/search`).
- **Travel, Safety & Infrastructure**: Emergency telephone numbers (from Google `libphonenumber`), road driving side (`left`/`right`), mains voltage/frequency, [household supplies, localized plug descriptions and physical socket fit](docs/travel-plugs.md) (`travel`) and [country-specific plug standards and requirements](docs/travel-plugs.md#country-standards-and-requirements) (`travel.PlugUsages`)

</details>

## Lookup conventions

- `choros.ByRegion` includes all descendant regions in alpha-2 order. For example, `419` includes Brazil through South America, and `001` includes the entire country catalog.
- Country lookups and code decoders accept mixed ASCII case and surrounding whitespace. Non-ASCII letters inside codes such as `uſ` or `Ko` cannot stand in for ASCII letters. Free-text search and localized names retain Unicode matching.
- `choros.ByLanguage` and `locale.MatchAcceptLanguage` recognize three-letter language aliases such as `por` for `pt`. Negotiation returns the original supported tag. The `names` package resolves three-letter aliases in locale tags and ignores extension and private-use sequences during fallback. Exclusions apply across aliases.
- `locale.ParseBCP47` supports language, script, region and unique variants. Extensions and private-use subtags are unsupported. `ParseAcceptLanguage` skips malformed entries, including weights with more than three decimal places.
- Code lookups generally normalize input. Use canonical values for `IsValid`. For example, `ByAlpha2("br")` succeeds while `Alpha2("br").IsValid()` is false. Omit absent codes when serializing or use nullable SQL fields.
- `geo.Nearest` and `timezone.Nearest` return a zero result and zero distance for invalid coordinates. Check the returned ID because a valid location can also be zero kilometers away.

## Ranked search

`choros/search` provides ranked, diacritic-insensitive, typo-tolerant lookup across seven catalogs:

- `search.Countries(query)` — Exact ISO alpha/numeric codes, IOC/FIFA codes, `.ccTLD`s, flags (`🇯🇵`) and `+calling` codes take precedence over multilingual CLDR names, native endonyms (`Ελλάδα`, `Magyarország`), aliases and demonyms.
- `search.Subdivisions(query, countries...)` — Matches ISO 3166-2 codes, optional country-scoped local suffixes (`search.Subdivisions("CA", choros.US)`), and subdivision names (including bracketed alternates such as `Cataluña` and `libaddressinput` Latin/local names such as `Tokyo` → `JP-13`).
- `search.Currencies(query)` — Matches ISO 4217 alpha/numeric codes, base & localized CLDR currency symbols (`R$`, `r$`, `€`, `US$`, `JP¥`, `$` → `USD` first by country adoption count), and English/localized CLDR currency names across all 26 locales, preferring active currencies on ties.
- `search.Timezones(query)` — Matches canonical IANA IDs, legacy IANA aliases (`Asia/Calcutta`, `US/Eastern`), city names & localized CLDR exemplar cities (`São Paulo`, `サンパウロ`, `kiev`), zone comments, and (at secondary priority) localized country names.
- `search.Languages(query)` — Matches ISO 639-1/2/3 codes, English names, native endonyms (`Deutsch`, `日本語`), and CLDR localized names across all 26 locales, preferring shorter canonical codes on ties.
- `search.Scripts(query)` — Matches ISO 15924 4-letter codes, English names, and CLDR localized names across all 26 locales.
- `search.Groups(query)` — Matches group codes (`EU`, `MERCOSUR`), English names, categories (`economic`, `regional`), CLDR localized names, English catalog names for other groups in English locales (`Group of Seven` for `G7`), and the reviewed Wikidata labels in other locales (`União Africana` for `AU`).

Text matches rank exact labels first, followed by prefixes, word prefixes, substrings, and one-edit typos (insertion, deletion, substitution, or adjacent transposition) for queries of four or more characters. Indexes build lazily on first use. See the [performance report](docs/performance.md) for binary sizes, startup costs, and first versus repeated query timings.

## Holiday coverage

| Calendar | Initial years | Publisher and scope |
| AR | 2026–2030 | 2026 dates from the [official calendar](https://www.argentina.gob.ar/feriados), with tourism days set by [Resolución 164/2025](https://www.boletinoficial.gob.ar/detalleAviso/primera/336753/20251226); later years calculated under [Ley 27.399](https://www.argentina.gob.ar/normativa/nacional/ley-27399-281835) and [Decreto 614/2025](https://www.argentina.gob.ar/normativa/nacional/416911/texto). Includes optional Jueves Santo and tourism days; 2027–2030 weekend transfers and tourism days are not designated. |
|---|---|---|
| AT | 2026–2030 | Calculated nationwide statutory holidays under [Arbeitsruhegesetz § 7](https://www.ris.bka.gv.at/GeltendeFassung.wxe?Abfrage=Bundesnormen&Gesetzesnummer=10008541) (13 days). |
| AU | 2026–2030 | National Fair Work Act holidays and standard weekend substitutes (`Calculated`). State and territory additions are in `AU-*`. |
| AU-* (all 8 states/territories) | 2026–2030 | Statewide holidays under each official government schedule and statute (`Calculated`), including NSW/ACT/WA additional Anzac days in 2026 and the applicable state/territory Anzac rules in 2027, plus WA's changed schedule from 2028. Excludes Brisbane Ekka, regional show/cup/regatta holidays, and Christmas/New Year's Eve part-day holidays. Victoria's AFL Grand Final Friday is included only for 2026, the published date. |
| BE | 2026–2030 | Calculated nationwide statutory holidays ([10 wettelijke feestdagen](https://www.belgium.be/nl/over_belgie/land/belgie_in_een_notendop/feestdagen)). |
| BG | 2026–2030 | Calculated statutory public holidays under [Labour Code Art. 154](https://www.government.bg/) using Orthodox Easter (14 days plus Art. 154(2) next-working-day substitute rule for non-Easter weekend holidays, marked `Observed: true`; excludes schools-only Nov 1). |
| BR | 2026–2027 | 2026 is the [MGI federal calendar](https://www.gov.br/gestao/pt-br/assuntos/noticias/2025/dezembro/confira-o-calendario-oficial-de-feriados-nacionais-e-pontos-facultativos-em-2026/) with the [October amendment](https://www.gov.br/gestao/pt-br/assuntos/noticias/2026/outubro/ponto-facultativo-do-dia-do-servidor-publico-sera-transferido-para-30-de-outubro), including optional days with partial-day notes. 2027 is calculated from national statute (`Calculated`, without optional days) until the MGI ordinance is published. |
| BR-* (all 27 UFs) | 2026–2027 | Federal national holidays plus statewide statutory holidays under [Law 9.093/1995](https://www.planalto.gov.br/ccivil_03/leis/l9093.htm) and state legislation (`BR-AC` through `BR-TO`, including `BR-DF`, `BR-ES` Easter+8, `BR-RJ` Carnival Tuesday, and `BR-SC` Sunday observances). 2027 uses the calculated national holidays above with the same statewide rules. Excludes municipal holidays and federal/state optional leave. |
| CA | 2026–2030 | Calculated federal general holidays under the [Canada Labour Code](https://laws-lois.justice.gc.ca/eng/acts/L-2/page-22.html) (10 statutory days, including the *Holidays Act* July 2 rule when July 1 falls on a Sunday). |
| CA-* (all 13 provinces/territories) | 2026–2030 | Calculated statutory general holidays under each province or territory's employment/labour standards legislation (`CA-AB` through `CA-YT`, including Quebec French names and employer-choice Easter Monday marked `Optional`). Excludes public-service-only and optional civic days. |
| CH | 2026–2030 | *Bundesfeiertag* (August 1), the only nationwide holiday. Use `ForSubdivision` for cantonal calendars. |
| CH-* (all 26 cantons) | 2026–2030 | August 1 plus the cantonal days treated like Sundays under labour law, from the [SECO table of 12 December 2024](https://www.seco.admin.ch/dam/de/sd-web/x5LtHPJdNis5/Anhang-Feiertage-Schweiz-Auszug-ArG-ArGV1-5-SECO-SB-2024-DE.pdf) (`Calculated`). Days limited to some districts or communes (`CH-AG`, `CH-FR`, `CH-SO`, `CH-NE`) or to an afternoon (May 1 in `CH-SO`) are `Optional` with a `Note`. Names use the canton's main language. Excludes customary days that SECO does not list, such as January 2 in `CH-ZH` and Whit Monday in `CH-GL`, and Geneva's move of August 1 to Monday when it falls on a Sunday. |
| CL | 2026–2030 | Calculated statutory holidays under [BCN / Ley 19.973](https://www.bcn.cl/leychile/navegar?idNorma=1098409) (`Ley 19.668` Monday shifts, `Ley 20.299` Oct 31 Friday shifts, `Ley 20.983` Sep 17 in 2027) and [Ley 21.357](https://www.bcn.cl/leychile/navegar?idNorma=1161547) winter solstice dates (`CL-21357`, CLT UTC-4). |
| CO | 2026–2030 | Calculated statutory holidays under [Ley 51 de 1983](https://www.funcionpublica.gov.co/eva/gestornormativo/norma.php?i=4106) (*Ley Emiliani* Monday shifts) and Ley 2578 de 2026 Art. 6 (adding July 9 Chiquinquirá, effective June 1, 2026; 19 days, or 18 in 2030 when two shifted feasts coincide on July 1). |
| CY | 2026–2030 | Bank holidays published by the [Central Bank of Cyprus](https://www.centralbank.cy/el/the-bank/working-hours-bank-holidays) for 2026–2028 (`Confirmed`), calculated from the same dates for 2029–2030 using Orthodox Easter (15 days; no weekend substitution). Easter Tuesday is marked `Bank`. Excludes Christmas Eve, which some public bodies observe but the bank schedule omits. |
| CZ | 2026–2030 | Calculated statutory non-working days under [Act No. 245/2000 Coll.](https://www.zakonyprolidi.cz/cs/2000-245) (13 days, including Dec 24; no weekend substitution). |
| DE | 2026–2030 | Bundesbank nationwide schedules for [2026](https://www.bundesbank.de/resource/blob/764518/84d26dc9e3e0cc1e6e3042290df060ff/472B63F073F071307366337C94F8C870/feiertage-in-deutschland-1-data.pdf) and [2027](https://www.bundesbank.de/resource/blob/764518/3629a4cd43381209f860d4e5a190fede/472B63F073F071307366337C94F8C870/feiertage-in-deutschland-1-data.pdf) (`Confirmed`), plus statutory nationwide holidays through 2030 (`Calculated`). |
| DE-* (all 16 *Länder*) | 2026–2030 | Nationwide German holidays plus statewide statutory *Feiertagsgesetze* (`DE-BB` through `DE-TH`, including Saxony's *Buß- und Bettag* and Berlin's one-off `2028-06-17` holiday). Excludes municipality-only observances (such as *Mariä Himmelfahrt* in parts of Bavaria or *Fronleichnam* in parts of Saxony and Thuringia). |
| DK | 2026–2030 | Calculated statutory public holidays (10 days, reflecting abolition of *Store bededag* under [Lov nr. 214 af 6. marts 2023](https://www.retsinformation.dk/eli/lta/2023/214)). |
| EE | 2026–2030 | Calculated statutory public holidays under [Pühade ja tähtpäevade seadus](https://www.riigiteataja.ee/akt/127011998005) (12 days; no weekend shift). |
| ES and ES-* (all 19 communities/cities) | 2026–2027 | Official BOE resolutions for [2026](https://www.boe.es/diario_boe/xml.php?id=BOE-A-2025-21667) and [2027](https://www.boe.es/diario_boe/xml.php?id=BOE-A-2026-21254) (`Confirmed`). Country lookups return national holidays common to all 19 autonomous communities and cities; use `ForSubdivision` for full regional calendars (excludes municipal and Canary island-specific dates). |
| FI | 2026–2030 | Calculated statutory public holidays per [Helsinki University Almanac Office](https://almanakka.helsinki.fi/en/flag-days-and-holidays/flag-days-in-finland/) (13 days, including Saturday *Juhannuspäivä* and *Pyhäinpäivä*). |
| FR | 2006–2031 | [DINUM](https://www.data.gouv.fr/dataservices/jours-feries) metropolitan baseline, without regional extras. A date shared by two celebrations has the feed's single label. |
| GB and GB-* | 2021–2029 | [GOV.UK bank holidays](https://www.gov.uk/bank-holidays.json). Country lookups return dates common to all divisions. Use `ForSubdivision` for full `GB-ENG`, `GB-WLS`, `GB-SCT` or `GB-NIR` calendars. |
| GR | 2026–2030 | Calculated mandatory statutory public holidays under [Law 4808/2021 Art. 60](https://www.hli.gov.gr/) using Orthodox Easter Monday (9 days; excludes sector-specific Clean Monday, Good Friday, and Whit Monday). |
| HR | 2026–2030 | Calculated statutory non-working days under [NN 110/2019](https://narodne-novine.nn.hr/clanci/sluzbeni/2019_11_110_2212.html) (14 days; no weekend shift). |
| HU | 2026–2030 | Calculated statutory public holidays under [Act I of 2012 § 102(1)](https://net.jogtar.hu/jogszabaly?docid=a1200001.tv) (12 days, including Dec 24 *Szenteste* added permanently by Act LXXII of 2026, effective Nov 14, 2026; no automatic weekend shift). |
| IE | 2026–2030 | Calculated statutory public holidays under [Organisation of Working Time Act 1997](https://www.irishstatutebook.ie/eli/1997/act/20/enacted/en/html) and [S.I. No. 50/2022](https://www.irishstatutebook.ie/eli/2022/si/50/made/en/html) (10 days, including Feb 1 Friday rule for St. Brigid's Day in 2030). |
| IT | 2026–2030 | Calculated nationwide statutory holidays under [Law 260/1949](https://www.normattiva.it/uri-res/N2Ls?urn:nir:stato:legge:1949-05-27;260) and [Law 151/2025](https://www.normattiva.it/uri-res/N2Ls?urn:nir:stato:legge:2025-10-08;151) (13 days, including reinstated October 4 *San Francesco d'Assisi*). Excludes municipal patron-saint days. |
| JP | 2021–2027 | [Cabinet Office of Japan](https://www8.cao.go.jp/chosei/shukujitsu/syukujitsu.csv) official national holidays (`Confirmed`), distinguishing Article 3(2) substitute holidays (`Observed: true`) from Article 3(3) Citizen's Holidays. |
| LT | 2026–2030 | Calculated statutory public holidays under [Labour Code Art. 123](https://www.e-tar.lt/portal/lt/legalAct/TAR.52EE1A9C8D46) (16 days, including Mother's Day, Father's Day, and Nov 2 All Souls' Day). |
| LU | 2026–2030 | Calculated statutory public holidays under [Labour Code Art. L.232-2](https://legilux.public.lu/) (11 days, including May 9 Europe Day). |
| LV | 2026–2030 | Calculated statutory public holidays under [Par svētku, atceres un atzīmējamām dienām](https://likumi.lv/ta/id/72654-par-svetku-atceres-un-atzimejamam-dienam) (15 days plus Monday shift when May 4 or Nov 18 falls on a weekend, marked `Observed: true`). |
| MT | 2026–2030 | Calculated national and public holidays under the [National Holidays and Other Public Holidays Act (Cap. 252)](https://legislation.mt/eli/cap/252/eng/pdf) (14 days; weekend holidays add leave instead of a substitute date). |
| MX | 2026–2030 | Calculated statutory holidays under [Ley Federal del Trabajo Art. 74](https://www.diputados.gob.mx/LeyesBiblio/ref/lft.htm), including sexennial October 1 presidential inauguration years (2030). |
| NL | 2026–2030 | Calculated under [Algemene termijnenwet Art. 3](https://wetten.overheid.nl/BWBR0002448/), including Sunday-to-Saturday *Koningsdag* rule, *Goede Vrijdag* (`Optional`), and 5-year lustrum *Bevrijdingsdag* (`National` in 2030, `Optional` in 2026–2029). |
| NO | 2026–2030 | Calculated statutory holidays under [Lov om helligdager og helligdagsfred](https://lovdata.no/dokument/NL/lov/1995-02-24-12) and [Lov om 1 og 17 mai](https://lovdata.no/dokument/NL/lov/1947-04-26-1) (in 2027, *Grunnlovsdagen* coincides with *Andre pinsedag*). |
| NZ | 2026–2030 | Statutory public holidays under [Holidays Act 2003](https://www.legislation.govt.nz/act/public/2003/0129/latest/whole.html) (Mondayised/Tuesdayised for a Monday–Friday schedule) and [Matariki Act 2022](https://www.legislation.govt.nz/act/public/2022/0014/latest/whole.html) (`Confirmed` Matariki dates). Excludes regional anniversary days. |
| PL | 2026–2030 | Calculated statutory holidays under [Act of 18 January 1951](https://isap.sejm.gov.pl/isap.nsf/DocDetails.xsp?id=WDU19510040028) and [Dz.U. 2024 poz. 1965](https://isap.sejm.gov.pl/isap.nsf/DocDetails.xsp?id=WDU20240001965) (14 days, including Dec 24 *Wigilia* from 2025). |
| PT | 2026–2030 | Calculated from [Labour Code article 234](https://diariodarepublica.pt/dr/detalhe/lei/8-2016-74007209) using Gregorian Easter. |
| RO | 2026–2030 | Calculated statutory public holidays under [Labour Code (Law 53/2003) Art. 139](https://legislatie.just.ro/) using Orthodox Easter (17 days, including Jan 6–7; coinciding dates merge into `Note`, e.g. June 1 in 2026). |
| SE | 2026–2030 | Calculated statutory holidays under [Lag (1989:253) om allmänna helgdagar](https://www.riksdagen.se/sv/dokument-och-lagar/dokument/svensk-forfattningssamling/lag-1989253-om-allmanna-helgdagar_sfs-1989-253/) (13 days, including June 6 and Saturday *Midsommardagen* / *Alla helgons dag*). |
| SG | 2026–2027 | Singapore Ministry of Manpower datasets for [2026](https://data.gov.sg/datasets/d_149b61ad0a22f61c09dc80f2df5bbec8/view) and [2027](https://data.gov.sg/datasets/d_0ba69fc6d56717ff0bf8083c6af3bb84/view) (`Confirmed`). Includes the 11 gazetted dates each year and separately listed Mondays (`Observed: true`) for a [Sunday rest day](https://www.mom.gov.sg/employment-practices/public-holidays). |
| SI | 2026–2030 | Calculated statutory work-free holidays under [ZPDPD](https://www.pisrs.si/Pis.web/pregledPredpisa?id=ZAKO572) (15 days, including Jan 2 and May 2; excludes working state holidays). |
| SK | 2026–2030 | Calculated statutory non-working holidays under [Act No. 241/1993 Coll.](https://www.slov-lex.sk/) (11 days in 2026 with May 8 & Sep 15 temporary working days, 13 in 2027–2030; excludes working state holidays Sep 1 and Nov 17). |
| US | 2026–2030 | [OPM](https://www.opm.gov/policy-data-oversight/pay-leave/federal-holidays/) nationwide federal employee observances for a Monday–Friday schedule. Excludes local inauguration holidays. |
| ZA | 2026–2030 | Calculated statutory public holidays under [Public Holidays Act 36 of 1994](https://www.gov.za/documents/public-holidays-act) (12 Schedule 1 days plus Sunday-to-Monday rule under s 2(1), marking Monday `Observed: true`). |

Use `holidays.ForCountry(country)` or `holidays.ForSubdivision(region)` to obtain a `holidays.Calendar` handle with `Coverage`, `HasCoverage`, `Sources`, `Holidays`, `IsHoliday`, `HolidayOn`, `NextHoliday`, `IsBusinessDay`, `NextBusinessDay`, `AddBusinessDays`, `BusinessDaysBetween` and `Between`. Call `holidays.SupportedCountries()` and `holidays.SupportedSubdivisions()` to list covered calendars, `cal.Coverage()` for the exact years in your build, and `cal.Sources()` for provenance. Published schedules can change. `Confirmed` means the publisher listed the date; `Calculated` indicates a date derived from a statutory rule. These calendars do not determine whether a particular workplace closes.

`ByCountry` and `Calendar.Holidays` return nil for unsupported requests. Use `Holiday.EnglishName()` for an English label with fallback to the local name. Entries use local-language names and midnight UTC to represent civil dates. Compare date components directly. `IsHoliday` and `NextHoliday` use the input's local date, skip optional days and return false outside coverage. `NextHoliday` is strictly after the input date. `HolidayOn` (also available as `holidays.HolidayOn(country, t)`) uses the same local date but returns the entry itself, including optional days, so check `Holiday.Type` before treating it as a closure. Use `IsHoliday` when only non-optional holidays count.

To persist a calendar, store `cal.String()` and reconstruct it with `ForCountry` or `ForSubdivision`. Marshaling the handle itself produces `{}`. Equal dates in `BusinessDaysBetween` still require coverage for that year.

For working-date arithmetic, call `IsBusinessDay`, `NextBusinessDay`, `AddBusinessDays` or `BusinessDaysBetween` on a `Calendar` (for example `holidays.ForSubdivision("DE-BY")` or `holidays.ForSubdivision("BR-SP")`), or use the package-level country shortcuts `holidays.IsBusinessDay`, `holidays.NextBusinessDay`, `holidays.AddBusinessDays` and `holidays.BusinessDaysBetween`. These skip the parent country's CLDR weekends and non-optional holidays. Check `errors.Is(err, holidays.ErrNoCoverage)` if a required year is unavailable, or preflight a year with `HasCoverage`. Addition requires the start year and all years visited. Counting uses the half-open interval from the earlier date up to the later date, with a negative result for reversed dates.

`Between(start, end)` lists the entries in the same half-open range, across years and in ascending order, and returns `ErrNoCoverage` instead of partial results. It includes optional days and weekend holidays, so its length is not the number of working days lost.

### Refreshing holiday snapshots

Run `go run ./internal/gen -fetch-holidays -verify` to fetch the configured documents, validate and normalize them into CSV, update the SHA-256 manifest and regenerate the offline catalog. Requests are retried after timeouts and server errors. If a source still fails, that country keeps its previous calendar, the others are refreshed, and the command exits with an error. The holiday workflow checks daily and prepares a review PR on Mondays or manual dispatch. The workflow also runs `go run ./internal/gen -check-holiday-notices` to review Brazilian ordinances on the current and previous years’ MGI indexes, search the [official gazette](https://pesquisa.in.gov.br/imprensa/core/start.action) for the next calendar, and flag newer schedules from [Singapore MOM](https://data.gov.sg/collections/691/view), [Spain’s BOE](https://www.boe.es/buscar/boe.php) and the [Bundesbank](https://www.bundesbank.de/en/tasks/payment-systems/target/common-components-of-target-services). The check compares calendar years with the schedules already reviewed, even when calculated dates extend further. The workflow opens one GitHub issue per candidate, and the catalog does not change. Incorporating a new schedule requires reviewing its dates and updating the generator. Statutory calendars (`AT`, `BE`, `BG`, `BR` 2027 national holidays, `BR-*` state extras, `CA` / `CA-*`, `CH` / `CH-*`, `CL`, `CO`, `CY`, `CZ`, `DE` / `DE-*`, `DK`, `EE`, `FI`, `GR`, `HR`, `HU`, `IE`, `IT`, `LT`, `LU`, `LV`, `MT`, `MX`, `NL`, `NO`, `NZ`, `PL`, `PT`, `RO`, `SE`, `SI`, `SK`, and `ZA`) are maintained separately in `internal/gen/holiday_rules.go`, and Swiss rules live in `internal/gen/holiday_switzerland.go`. Brazil's 2027 national holidays are calculated from Leis 662/1949, 6.802/1980 and 14.759/2023, not inferred from 2026. Good Friday follows the MGI federal listing, since Lei 9.093/1995 leaves it to municipal law. Official 2027 rows in `holidays_br.csv` replace them once added. Later Brazilian years are not calculated.

## Business days and timezones

Use `preferences.AddBusinessDays` and `preferences.BusinessDaysBetween` for weekend rules alone. Addition skips dates removed by a time zone change, as does counting when both endpoints share a location. Unknown countries default to a Saturday–Sunday weekend. Use [`holidays.Calendar`](#holiday-coverage) to also skip public holidays. For example, one working day after December 24, 2026 in Brazil is December 25 under weekend rules and December 28 under the federal calendar.

Both packages count from the earlier date inclusive to the later date exclusive. Reversing the dates negates the count. Each date uses its own location. Convert both instants to the same zone first when counting days for one office.

`preferences.AddBusinessDaysFunc` checks a caller-supplied holiday function on working days only. It returns the zero time after 3,660 consecutive rejected working days. Check `IsZero()` when using a custom holiday calendar.

`timezone.Convert` preserves the instant. `OffsetAt` returns a signed `time.Duration` east of UTC, and `IsDST` reports daylight saving status at that instant. All three accept canonical IDs, catalog aliases, `UTC` and `Etc/UTC` case-insensitively. Both UTC identifiers round-trip through JSON and SQL. For geographic aliases use `Resolve` or `Canonical`. For `ID.LoadLocation` use a canonical ID or UTC identifier. Neither UTC identifier has a geographic record in `ByID`. Unrecognized zones (including from `ID.LoadLocation`) return errors wrapping `timezone.ErrUnknownZone`. Rules come from Go's `time.LoadLocation`. Applications without system zone data can import `time/tzdata`.

## Validation and formatting

- `phone.ParseE164` returns the first result from `ParseE164Candidates` (invalid inputs wrap `phone.ErrInvalidNumber`). `phone.Parse(raw, defaultCountry)` also accepts domestic national numbers (with or without a trunk prefix) and `defaultCountry`'s international dialing prefix, while `phone.FormatE164` converts valid national input to canonical E.164. When both interpretations are valid, `Parse` prefers the international prefix. Use `FormatE164` for explicitly domestic input. The 15-digit limit includes the country calling code and also applies to international display formatting. When the origin pattern fails, shared-code dialing requires a known number type in another territory. Domestic input uses bundled national-prefix parsing rules, including Argentina's mobile `0…15…` form and Belarus's `0`, `8` and `80` prefixes. Use canonical E.164 for storage. Leading digits and number-type patterns help distinguish territories sharing a calling code. Some mobile ranges overlap. `FormatDialing` rejects numbers that fail the destination's general pattern or length checks.
- `phone.ParseWithExtension` also accepts written extensions, such as `ext. 123` or `x123`, and RFC 3966 `tel:` URIs with a global number. It returns the extension separately, and `Number.RFC3966(extension)` writes the URI. `Parse` still rejects extensions.
- `currency.RoundCash` rounds an amount to the smallest cash step in CLDR, such as 0.05 for CHF, with ties away from zero. `CashIncrement` returns the step. CLDR lists steps per currency, so practices that vary by country, such as cash rounding in some euro countries, are not covered. Amounts use `Currency.MinorUnits`, which follows CLDR and can differ from ISO 4217 (HUF has 0).
- `currency.FormatMinor` uses the destination country's CLDR standard pattern for grouping, symbol placement and negative amounts. It keeps the catalog symbol, Latin digits and ordinary spaces between the amount and symbol. Use `currency.FormatMinorWithSymbol` or `names.FormatMinor(amountMinor, code, country, locale)` to apply a CLDR localized currency symbol. Output can change across locales, including right-to-left marks and a trailing symbol in Bahrain.
- `address.Validate` returns all missing required fields and checks supplied postal codes, in upper or lower case, where a pattern exists. A nil result means these checks passed. Delivery and street existence are outside its scope.

## Design Notes

- **Immutable static catalog:** All lookup and query functions return defensive copies of slice fields (`Aliases`, `CallingCodes`, `Currencies`, `Languages`, `Countries`, `Successors`), so mutating returned values never corrupts package state.
- **English / ISO-canonical names:** `Country.Name`, `OfficialName`, and `ByName` in the root package use English/ISO-canonical names plus selected common aliases (e.g., `"Brasil"`, `"Türkiye"`, `"USA"`). For per-locale display names and localized `CountryByName` / `CountryByAnyName` (as well as currency, language, and script) lookups across 26 CLDR locales with BCP 47 + CLDR parentLocales fallback (`zh-Hant-TW` → `zh-Hant` → `zh`, `es-CO` → `es-419` → `es`, `es-ES` → `es`, `pt-PT` → `pt`), import `github.com/tabularium-orbis/choros/names`.
- **Explicit user-assigned codes:** Widely used ISO 3166-1 user-assigned entries such as `XK` (Kosovo) are included with `Country.UserAssigned == true` and `Alpha2("XK").IsUserAssigned() == true`. Call `choros.Official()` to get strictly official ISO 3166-1 entries only.
- **Standard library codecs & SQL integration:** All domain code types (`Alpha2`, `Alpha3`, `Numeric`, `RegionCode`, `CallingCode`, `subdivision.Code`, `historic.Code`, `timezone.ID`, `locale.Tag`, and `group.Code` validate catalog membership via `IsValid`; root-level `CurrencyCode`, `LanguageCode`, and `ScriptCode` validate syntax via `IsValidFormat`, with catalog membership in `choros/currency` and `choros/locale`) implement `encoding.TextMarshaler`/`TextUnmarshaler`, `encoding.TextAppender` (`AppendText`), `encoding/json` (`Marshaler`/`Unmarshaler`), Go 1.27 `encoding/json/v2` streaming (`MarshalerTo`/`UnmarshalerFrom`, build-tagged for Go 1.27+ while keeping Go 1.24 compatibility), and `database/sql` (`Scanner` + `driver.Valuer`, compatible with `sql.Null[T]`). Iterators such as `choros.AllSeq` and `choros.OfficialSeq` avoid building a full result slice. Individual records can still allocate when their slice fields are copied.

## Code Generation

Run this command from the repository root to verify snapshot sizes and SHA-256 hashes against the [manifest](internal/gen/data/MANIFEST.json) and rebuild the Go catalogs offline. The generator combines those snapshots with curated data and rules in [`internal/gen`](internal/gen), including land borders and statutory holidays.

```bash
go generate ./...
```

To reproduce the monthly refresh, fetch all four upstream branches and record their resolved commit IDs. This command writes snapshots and regenerates the catalogs. See [Updating standards data](CONTRIBUTING.md#updating-standards-data) for partial refreshes.

```bash
go run ./internal/gen -fetch -iso-codes-ref=main -cldr-ref=main -libphonenumber-ref=master -tz-ref=main
```
