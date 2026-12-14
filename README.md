# choros

[![Go Reference](https://pkg.go.dev/badge/github.com/cesarsl/choros.svg)](https://pkg.go.dev/github.com/cesarsl/choros)
[![CI](https://github.com/cesarsl/choros/actions/workflows/ci.yml/badge.svg)](https://github.com/cesarsl/choros/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/go-1.23%2B-00ADD8.svg)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Zero Dependencies](https://img.shields.io/badge/dependencies-0-brightgreen.svg)](#)

**choros** (from Greek *χῶρος*, *khôros* — place/territory, and *χωρογραφία*, the art of describing regions and territories) is a zero-dependency Go library that unifies international country, territory, subdivision, currency, language, script, coordinate, and regional standards into a fast, strongly-typed, idiomatic Go module.

## Standards Covered

- **ISO 3166-1**: Country & territory codes (`Alpha2`, `Alpha3`, `Numeric` with preserved leading zeros), plus widely used user-assigned codes such as `XK` (Kosovo) flagged with `Country.UserAssigned == true` so strict official-only callers can filter `!c.UserAssigned`
- **ISO 3166-2**: Country subdivisions (`choros/subdivision`)
- **ISO 3166-3**: Formerly used country codes (`choros/historic`)
- **ISO 4217**: Currencies, numeric codes, symbols, and minor units (`choros/currency`)
- **ISO 639-1 / 639-2 / 639-3**: Languages (`choros/locale`)
- **ISO 15924**: Scripts (`choros/locale`)
- **BCP 47**: Language tag parsing and formatting (`choros/locale`)
- **UN M.49**: Regional & continental codes (`RegionCode`)
- **ITU-T E.164**: International calling codes (`CallingCode`, `ByCallingCode`, longest-prefix `ByPhoneNumber`) and flag emojis (`Alpha2.Flag`)
- **ISO 6709**: Capital / centroid geographic coordinates (`Coordinates`)
- **IANA Time Zone Database**: Canonical timezones linked to countries and coordinates (`choros/timezone`)
- **Unicode CLDR Localized Names**: Per-locale country display names and reverse lookups across 24 CLDR locales (20 base languages + `en-GB`, `es-419`, `pt-PT`, `zh-Hant`) with BCP 47 fallback (`choros/names`)
- **Unicode CLDR Regional Preferences**: Default preferred language, measurement system, temperature unit, paper size, number separators, postal code regex validation, date order/format (`DMY`/`MDY`/`YMD`), clock hour cycle (12h/24h), first day of week, and weekend days (`choros/preferences`)
- **Travel, Safety & Infrastructure**: Emergency telephone numbers (from Google `libphonenumber`), road driving side (`left`/`right`), mains voltage/frequency, and IEC power plug types (`choros/travel`), plus International Olympic Committee (`IOCCode` / `ByIOC`) codes

## Installation

```bash
go get github.com/cesarsl/choros
```

## Quick Start

```go
package main

import (
	"fmt"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/currency"
	"github.com/cesarsl/choros/historic"
	"github.com/cesarsl/choros/locale"
	"github.com/cesarsl/choros/names"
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

	// Subdivisions
	states := subdivision.Of("BR")
	fmt.Printf("Brazil subdivisions: %d\n", len(states))

	// Currencies
	brl, _ := currency.ByCode("BRL")
	fmt.Printf("%s (%s, minor units=%d)\n", brl.Name, brl.Symbol, brl.MinorUnits)

	// BCP 47 parsing
	tag, _ := locale.ParseBCP47("pt-Latn-BR")
	fmt.Printf("lang=%s script=%s region=%s\n", tag.Language, tag.Script, tag.Region)

	// Localized names with CLDR parentLocales fallback
	sa, _ := names.Country("SA", "es-CO")
	fmt.Println(sa) // Arabia Saudita

	// Regional preferences (preferred language, units, numbers, postal, clock, week)
	prefs, _ := preferences.ByCountry("BR")
	fmt.Printf("BR: lang=%s units=%s dec=%q zipValid=%v\n",
		prefs.PreferredLanguage, prefs.MeasurementSystem, prefs.DecimalSeparator,
		preferences.ValidatePostalCode("BR", "01310-100"))

	// Travel, emergency numbers & electrical standards
	tr, _ := travel.ByCountry("BR")
	fmt.Printf("BR travel: drive=%s %dV/%dHz plugs=%v emergency=%v\n",
		tr.DrivingSide, tr.Voltage, tr.Frequency, tr.PlugTypes, tr.EmergencyNumbers)

	// IANA timezones
	zones := timezone.ByCountry("BR")
	fmt.Printf("Brazil timezones: %d (primary: %s)\n", len(zones), zones[0].ID)

	// Historic ISO 3166-3 codes
	su, _ := historic.ByCode("SUHH")
	fmt.Printf("%s (%s) -> %v\n", su.Name, su.Withdrawn, su.Successors)
}
```

## Design Notes

- **Immutable static catalog:** All lookup and query functions return defensive copies of slice fields (`Aliases`, `CallingCodes`, `Currencies`, `Languages`, `Countries`, `Successors`), so mutating returned values never corrupts package state.
- **English / ISO-canonical names:** `Country.Name`, `OfficialName`, and `ByName` in the root package use English/ISO-canonical names plus selected common aliases (e.g., `"Brasil"`, `"Türkiye"`, `"USA"`). For per-locale display names and localized `ByName` / `ByAnyName` lookups across 24 CLDR locales with BCP 47 + CLDR parentLocales fallback (`zh-Hant-TW` → `zh-Hant` → `zh`, `es-CO` → `es-419` → `es`, `es-ES` → `es`, `pt-PT` → `pt`), import `github.com/cesarsl/choros/names`.
- **Explicit user-assigned codes:** Widely used ISO 3166-1 user-assigned entries such as `XK` (Kosovo) are included with `Country.UserAssigned == true` and `Alpha2("XK").IsUserAssigned() == true`. Call `choros.Official()` to get strictly official ISO 3166-1 entries only.

## Code Generation

All datasets are compiled into `*_gen.go` files from checksum-verified snapshots under `internal/gen/data/` (tracked in `internal/gen/data/MANIFEST.json`) with zero runtime file I/O:

```bash
go generate ./...
```

To refresh snapshots reproducibly from pinned upstream refs (Debian `iso-codes`, Unicode CLDR, IANA Language Subtag Registry) and update `MANIFEST.json`:

```bash
go run ./internal/gen -fetch -iso-codes-ref=main -cldr-ref=main
```
