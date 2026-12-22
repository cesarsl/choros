# Choros next work

## Resume here

Wait for MGI's national 2027 calendar, then extend `BR` and all 27 state calendars together. The daily holiday workflow checks the MGI indexes and reports new ordinances for review. The [current 2026 MGI index](https://www.gov.br/gestao/pt-br/acesso-a-informacao/institucional/atos-normativos/2026/2026-portarias) and the live check did not reveal a 2027 calendar on 2026-12-22. The live `go run ./internal/gen -check-holiday-notices` check also completed without new notices on that date. Do not infer future Brazilian dates. Once published, confirm the ordinance scope and dates, add a direct source, update the year-specific adapter, regenerate the catalog, and verify regional exceptions and business-day boundaries.

## Handoff as of 2026-12-22

- `main` is at `7ae44b1`. The latest release is `f7cf76e`, tagged [v1.20261221.2](https://github.com/tabularium-orbis/choros/releases/tag/v1.20261221.2). The final [CI run](https://github.com/tabularium-orbis/choros/actions/runs/50927440105) passed on Go 1.24 and 1.27.
- [PR #26](https://github.com/tabularium-orbis/choros/pull/26) added Singapore holidays for 2026–2027. [PR #27](https://github.com/tabularium-orbis/choros/pull/27) added Malay and Tamil localized names. [PR #28](https://github.com/tabularium-orbis/choros/pull/28) added daily checks for new annual holiday schedules. [PR #29](https://github.com/tabularium-orbis/choros/pull/29) prepared the release changelog.
- The catalog covers 37 countries, 79 subdivisions and 26 display locales. The remaining near-term coverage gap is Brazil 2027, including its 27 UFs. Published schedules and calculated statutory dates remain clearly distinguished.
- Japan's Cabinet Office says its 2028 national holiday schedule will be published in February 2027. Check then and add it if the source is available. Check Spain for its next annual BOE resolution when published. The daily checker now surfaces newer calendars from both publishers.
- Travel plug details and government websites are being prepared on separate branches, plugs first. Of 534 country and plug pairs, 235 still have no source and stay `PlugUnknown`. Subdivision and tourism websites are on hold until they have a review process.
- Preserve offline operation, zero runtime dependencies and Unicode matching for names.

## Brazil 2027 implementation notes

- Inspect [holiday generation](../internal/gen/holidays.go), [Brazil state rules](../internal/gen/holiday_rules.go) and [generator tests](../internal/gen/holidays_test.go). `parseBrazil` currently expects the 2026 MGI schedule and October amendment. Add the new year without changing the amendment's 2026-only scope.
- Keep federal optional days and partial-day notes on `BR` only. Extend all UF calendars from national holidays plus their statutory extras. Review BR-RJ Carnival Tuesday, BR-ES Easter plus eight days and BR-SC Sunday observances. Exclude municipal dates.
- Test observed dates, year boundaries, regional differences and missing coverage. Check business-day addition and counting around December and January. Update the README coverage table, provenance and changelog.

## Verification and delivery

Follow [CONTRIBUTING.md](../CONTRIBUTING.md) for targeted refreshes, manifest handling and performance checks. Run from the module root.

```sh
go generate ./...
git diff --stat
make lint
go test -race ./...
MIN_PUBLIC_COVERAGE=93 MIN_GEN_COVERAGE=85 make coverage
python3 -B -m unittest internal.test_footprint
sh internal/api.sh
```

Review generated changes and source attribution before opening a PR. CI checks size and allocation increases of at least 15% that also meet per-metric minimums. Timings are advisory. Wait for both Go jobs before merging.
