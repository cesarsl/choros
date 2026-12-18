# choros

[![Go Reference](https://pkg.go.dev/badge/github.com/cesarsl/choros.svg)](https://pkg.go.dev/github.com/cesarsl/choros)
[![CI](https://github.com/cesarsl/choros/actions/workflows/ci.yml/badge.svg)](https://github.com/cesarsl/choros/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/go-1.24%2B-00ADD8.svg)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Zero Dependencies](https://img.shields.io/badge/dependencies-0-brightgreen.svg)](#)

**choros** (from Greek *χῶρος*, *khôros* — place/territory, and *χωρογραφία*, the art of describing regions and territories) is a zero-dependency Go library that unifies international country, territory, subdivision, currency, language, script, coordinate, and regional standards into a fast, strongly-typed, idiomatic Go module.

## Standards Covered

- **ISO 3166-1**: Country & territory codes (`Alpha2`, `Alpha3`, `Numeric` with preserved leading zeros, typed constants like `choros.BR`/`choros.US`), demonyms (`Demonym`/`ByDemonym`), IANA ccTLDs (`TLD`/`ByTLD`), IOC (`IOCCode`/`ByIOC`), FIFA (`FIFACode`/`ByFIFA`), Vienna Convention vehicle oval codes (`VehicleCode`/`ByVehicleCode`), plus user-assigned codes such as `XK` (Kosovo) flagged with `Country.UserAssigned == true`
- **ISO 3166-2**: Country subdivisions with parent/child hierarchy (`TopLevel`, `Children`, `ByCategory`) and diacritic-insensitive search (`choros/subdivision`)
- **ISO 3166-3**: Formerly used country codes (`choros/historic`)
- **ISO 4217**: Currencies, numeric codes, symbols, minor units, typed constants (`currency.USD`, `currency.BRL`), CLDR minor-unit formatting (`FormatMinor`), and historical currencies per country (`HistoricalByCountry`) (`choros/currency`)
- **ISO 639-1 / 639-2 / 639-3 & ISO 15924**: Languages, per-country speaker shares & official status (`SpokenIn`, `OfficialIn`), scripts with `LTR`/`RTL` text direction & typed constants (`locale.ScriptLatn`), BCP 47 parsing, UTS #35 `Maximize`/`Minimize` via CLDR `likelySubtags`, and HTTP `Accept-Language` negotiation (`choros/locale`)
- **UN M.49**: Regional & continental codes (`RegionCode`)
- **ITU-T E.164 & Dialing Rules**: International calling codes (`CallingCode`, `ByCallingCode`, longest-prefix `ByPhoneNumber`), flag emojis (`Alpha2.Flag`), plus lightweight E.164 parsing/validation (`ParseE164`, `ParseE164Candidates`, `ValidateE164`) and domestic/international dialing rules (`FormatDialing`) from Google `libphonenumber` (`choros/phone`)
- **ISO 6709 & Geographic Topology**: Capital/centroid coordinates with Haversine `DistanceKm`/`DistanceMiles`/`Bearing` and `Nearest`, plus land borders (`Neighbors`, `SharesBorder`), `IsLandlocked`, and `IsIsland` (`choros/geo`)
- **IANA Time Zone Database**: Canonical timezones linked to countries and coordinates, legacy IANA `backward` alias resolution (`Canonical`, `Resolve`, `Aliases`), instant conversion (`Convert`, `OffsetAt`, `IsDST`), and `Nearest` lookup (`choros/timezone`)
- **Geopolitical & Economic Groupings**: `EU`, `EZ` (Eurozone), `UN` (from CLDR `territoryContainment`), plus `EEA`, `EFTA`, `SCHENGEN`, `SEPA`, `MERCOSUR`, `USMCA`, `ASEAN`, `G7`, `G20`, `OECD`, `NATO`, `BRICS`, `COMMONWEALTH`, and more with typed constants (`group.EU`, `group.SCHENGEN`) (`choros/group`)
- **ISO 13616 IBAN, ISO 9362 BIC/SWIFT & VAT/Tax ID Validation**: 88 IBAN country specifications with Mod-97-10 validation, `ComputeIBAN`, & print formatting, BIC/SWIFT parsing (`ParseBIC`/`ValidateBIC`), plus 51 country VAT/Tax ID validators including mathematical check digits for 19 countries (`choros/finance`)
- **Structured Postal Address Metadata**: Country-level address format templates, required/uppercase fields, postal code regexes/examples, localized field types (`ZIP`/`CEP`/`Postcode`, `State`/`Province`/`Prefecture`), field validation (`Validate`), and `Render` from Google `libaddressinput` (`choros/address`)
- **Unicode CLDR Localized Names**: Per-locale country, UN M.49 region (`Region`), and CLDR group (`Group`) display names plus case-/diacritic-insensitive reverse lookups across 24 CLDR locales (20 base languages + `en-GB`, `es-419`, `pt-PT`, `zh-Hant`) with BCP 47 fallback (`choros/names`)
- **Unicode CLDR Regional Preferences**: Default preferred language, measurement system, temperature unit, paper size, number separators, default calendar (`gregorian`, `buddhist`, `persian`, etc.), default numbering system (`latn`, `arab`, `arabext`), date order/format (`DMY`/`MDY`/`YMD`), clock hour cycle (12h/24h), first day of week, weekend days, and business-day helpers (`IsWeekend`, `IsBusinessDay`, `NextBusinessDay`, `AddBusinessDays`, `BusinessDaysBetween`) (`choros/preferences`)
- **Public holidays** — Official calendars for Brazil, metropolitan France, the United Kingdom and the United States, with coverage, source URLs, observed dates and UK subdivisions (`choros/holidays`).
- **Travel, Safety & Infrastructure**: Emergency telephone numbers (from Google `libphonenumber`), road driving side (`left`/`right`), mains voltage/frequency, and IEC power plug types (`choros/travel`)

## Installation

```bash
go get github.com/cesarsl/choros
```

## Quick Start

```go
package main

import (
	"fmt"
	"time"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/address"
	"github.com/cesarsl/choros/currency"
	"github.com/cesarsl/choros/finance"
	"github.com/cesarsl/choros/geo"
	"github.com/cesarsl/choros/group"
	"github.com/cesarsl/choros/historic"
	"github.com/cesarsl/choros/holidays"
	"github.com/cesarsl/choros/locale"
	"github.com/cesarsl/choros/names"
	"github.com/cesarsl/choros/phone"
	"github.com/cesarsl/choros/preferences"
	"github.com/cesarsl/choros/subdivision"
	"github.com/cesarsl/choros/timezone"
	"github.com/cesarsl/choros/travel"
)

func main() {
	// Core country lookups (O(1), immutable copies)
	br, ok := choros.ByAlpha2("BR")
	if ok {
		fmt.Printf("%s %s (%s, numeric=%s, calling=+%s)\n",
			br.Alpha2.Flag(), br.Name, br.Alpha3, br.Numeric, br.CallingCodes[0])
	}

	// Numeric codes preserve leading zeros
	alsoBR, _ := choros.ByNumeric("076")
	fmt.Println(alsoBR.Alpha2) // BR

	// Longest-prefix E.164 phone number lookup
	matches, cc, _ := choros.ByPhoneNumber("+1-809-555-0100")
	fmt.Printf("+%s -> %s\n", cc, matches[0].Alpha2) // +1809 -> DO

	// Shared calling codes can have several plausible territories.
	candidates, _ := phone.ParseE164Candidates("+61 412 345 678")
	for _, n := range candidates {
		fmt.Println(n.Country) // AU, CC, CX
	}

	// Subdivisions (diacritic-insensitive search + parent/child hierarchy)
	sp, _ := subdivision.ByName("BR", "Sao Paulo")
	fmt.Printf("Subdivision: %s (%s)\n", sp.Code, sp.Name) // BR-SP (São Paulo)

	// Currencies
	brl, _ := currency.ByCode("BRL")
	fmt.Printf("%s (%s, minor units=%d)\n", brl.Name, brl.Symbol, brl.MinorUnits)

	amount, _ := currency.FormatMinor(123456789, currency.INR, choros.IN)
	fmt.Println(amount) // ₹12,34,567.89

	// BCP 47 parsing, LikelySubtags & Accept-Language negotiation
	tag, _ := locale.ParseBCP47("pt-Latn-BR")
	fmt.Printf("tag=%s minimized=%s\n", tag, tag.Minimize()) // pt-Latn-BR, pt

	// Localized names with CLDR parentLocales fallback
	sa, _ := names.Country("SA", "es-CO")
	fmt.Println(sa) // Arabia Saudita

	// Geopolitical & economic groupings
	fmt.Printf("DE in EU=%v, CH in Schengen=%v, BR in Mercosur=%v\n",
		group.IsMember("DE", "EU"), group.IsMember("CH", "SCHENGEN"), group.IsMember("BR", "MERCOSUR"))

	// Geography & land borders
	fmt.Printf("US neighbors=%v CH landlocked=%v\n", geo.Neighbors("US"), geo.IsLandlocked("CH"))

	// IBAN & VAT/Tax ID validation
	iban, _ := finance.ParseIBAN("de89-3704 0044 0532 0130 00")
	fmt.Printf("IBAN=%s SEPA=%v BR CNPJ valid=%v\n",
		iban.Print, finance.IsSEPA(iban.Country), finance.ValidateVAT("BR", "11.222.333/0001-81"))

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

	// Skip Brazilian federal holidays as well as weekends.
	start := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)
	next := preferences.AddBusinessDaysFunc(choros.BR, start, 1, func(d time.Time) bool {
		return holidays.IsHoliday(choros.BR, d)
	})
	fmt.Println(next.Format(time.DateOnly)) // 2026-12-28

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
	local, err := timezone.Convert(monday, "US/Eastern")
	if err == nil {
		fmt.Println(local.Format(time.RFC3339)) // 2024-03-11T11:00:00-04:00
	}

	// Historic ISO 3166-3 codes
	su, _ := historic.ByCode("SUHH")
	fmt.Printf("%s (%s) -> %v\n", su.Name, su.Withdrawn, su.Successors)
}
```

## Holiday coverage

| Calendar | Initial years | Publisher and scope |
|---|---|---|
| BR | 2026 | [MGI federal calendar](https://www.gov.br/gestao/pt-br/assuntos/noticias/2025/dezembro/confira-o-calendario-oficial-de-feriados-nacionais-e-pontos-facultativos-em-2026/) with the [October amendment](https://www.gov.br/gestao/pt-br/assuntos/noticias/2026/outubro/ponto-facultativo-do-dia-do-servidor-publico-sera-transferido-para-30-de-outubro). Optional days include partial-day notes. |
| FR | 2006–2031 | [DINUM](https://www.data.gouv.fr/dataservices/jours-feries) metropolitan baseline, without regional extras. A date shared by two celebrations has the feed's single label. |
| GB | 2021–2029 | [GOV.UK bank holidays](https://www.gov.uk/bank-holidays.json). Country lookups return dates common to all divisions. Use `BySubdivision` for full GB-ENG, GB-WLS, GB-SCT or GB-NIR calendars. |
| US | 2026–2030 | [OPM](https://www.opm.gov/policy-data-oversight/pay-leave/federal-holidays/) nationwide federal employee observances for a Monday–Friday schedule. Excludes local inauguration holidays. |

Check `holidays.Coverage(country)` for the exact years in your build and `holidays.Sources(country)` for provenance. Published schedules can change. `Confirmed` means the publisher listed the date. These calendars do not determine whether a particular workplace closes.

`ByCountry` and `BySubdivision` return nil for unsupported requests. Entries use original-language names and midnight UTC to represent civil dates. Compare date components directly. `IsHoliday` and `NextHoliday` use the input's local date, skip optional days and return false outside coverage. `NextHoliday` is strictly after the input date. Check all years an interval may cross before using these helpers for business-day calculations.

### Refreshing holiday snapshots

Run `go run ./internal/gen -fetch-holidays -verify` to fetch the configured documents, validate and normalize them into CSV, update the SHA-256 manifest and regenerate the offline catalog. The holiday workflow checks daily and prepares a review PR on Mondays or manual dispatch. New Brazilian annual ordinances and amendments require adding the official URLs and reviewing the parser in `internal/gen/holidays.go`. No future Brazilian calendar is inferred from earlier years.

## Business days and timezones

`BusinessDaysBetween` includes the start date and excludes the end date. Reversing the dates negates the count. Each date uses its own location. Convert both instants to the same zone first when counting days for one office. Both counting and addition skip whole weeks using the country's CLDR weekend rules. Unknown countries default to Saturday and Sunday.

`AddBusinessDaysFunc` checks a caller-supplied holiday function on working days only. It returns the zero time after 3,660 consecutive rejected working days. Check `IsZero()` when using a custom holiday calendar.

`timezone.Convert` preserves the instant. `OffsetAt` returns a signed `time.Duration` east of UTC, and `IsDST` reports daylight saving status at that instant. All three accept canonical IDs, catalog aliases, `UTC` and `Etc/UTC`. They return errors for unknown zones or unavailable zone data. Rules come from Go's `time.LoadLocation`. Applications without system zone data can import `time/tzdata`.

## Validation and formatting

- `phone.ParseE164` returns the first result from `ParseE164Candidates`. Leading digits and number-type patterns help distinguish territories sharing a calling code. Some mobile ranges overlap. `FormatDialing` rejects numbers that fail the destination's general pattern or length checks.
- `currency.FormatMinor` uses the destination country's CLDR standard pattern for grouping, symbol placement and negative amounts. It keeps the catalog symbol, Latin digits and ordinary spaces between the amount and symbol. Output can change across locales, including right-to-left marks and a trailing symbol in Bahrain.
- `address.Validate` returns all missing required fields and checks supplied postal codes where a pattern exists. A nil result means these checks passed. Delivery and street existence are outside its scope.

## Design Notes

- **Immutable static catalog:** All lookup and query functions return defensive copies of slice fields (`Aliases`, `CallingCodes`, `Currencies`, `Languages`, `Countries`, `Successors`), so mutating returned values never corrupts package state.
- **English / ISO-canonical names:** `Country.Name`, `OfficialName`, and `ByName` in the root package use English/ISO-canonical names plus selected common aliases (e.g., `"Brasil"`, `"Türkiye"`, `"USA"`). For per-locale display names and localized `ByName` / `ByAnyName` lookups across 24 CLDR locales with BCP 47 + CLDR parentLocales fallback (`zh-Hant-TW` → `zh-Hant` → `zh`, `es-CO` → `es-419` → `es`, `es-ES` → `es`, `pt-PT` → `pt`), import `github.com/cesarsl/choros/names`.
- **Explicit user-assigned codes:** Widely used ISO 3166-1 user-assigned entries such as `XK` (Kosovo) are included with `Country.UserAssigned == true` and `Alpha2("XK").IsUserAssigned() == true`. Call `choros.Official()` to get strictly official ISO 3166-1 entries only.
- **Standard library codecs & SQL integration:** All validated domain code types (`Alpha2`, `Alpha3`, `Numeric`, `RegionCode`, `CallingCode`, `CurrencyCode`, `LanguageCode`, `ScriptCode`, `subdivision.Code`, `historic.Code`, `timezone.ID`, `locale.Tag`, and `group.Code`) implement `encoding.TextMarshaler`/`TextUnmarshaler`, `encoding.TextAppender` (`AppendText`), `encoding/json` (`Marshaler`/`Unmarshaler`), Go 1.27 `encoding/json/v2` streaming (`MarshalerTo`/`UnmarshalerFrom`, build-tagged for Go 1.27+ while keeping Go 1.24 compatibility), and `database/sql` (`Scanner` + `driver.Valuer`, compatible with `sql.Null[T]`). All collection packages also expose zero-slice-allocation `iter.Seq` iterators (`AllSeq`, `OfficialSeq`, etc.).

## Code Generation

All datasets are compiled into `*_gen.go` files from checksum-verified snapshots under `internal/gen/data/` (tracked in `internal/gen/data/MANIFEST.json`) with zero runtime file I/O:

```bash
go generate ./...
```

To refresh snapshots reproducibly from pinned upstream refs (Debian `iso-codes`, Unicode CLDR, IANA Language Subtag Registry) and update `MANIFEST.json`:

```bash
go run ./internal/gen -fetch -iso-codes-ref=main -cldr-ref=main
```
