# Holiday coverage review · 2026-12-21

**Prioritize Brazil once MGI publishes its 2027 schedule.** One federal update would extend 28 calendars. In the meantime, Singapore coverage for 2026–2027 has been added since the audit below.

## Catalog audit

On `main` at `3ec1d30` (latest local tag `v1.20261221.1`), all 36 countries and 79 subdivisions match the [README ranges](../README.md#holiday-coverage), with no missing years. I compared `holidays.Coverage` with `Calendar.Coverage` for countries and checked each supported subdivision directly. Every calendar returned sources with URLs and the expected country code.

| Last year | Countries | Subdivisions | Scope |
|---|---:|---:|---|
| 2026 | 1 | 27 | BR and all UFs |
| 2027 | 2 | 19 | ES and its communities and cities, JP |
| 2029 | 1 | 4 | GB and its divisions |
| 2030 | 31 | 29 | Remaining countries except FR, plus CA and DE subdivisions |
| 2031 | 1 | 0 | FR metropolitan baseline |

`Calendar.Sources` combines years. The holiday entries distinguish published dates from calculations. BR lists both MGI documents, while the UFs omit the optional October amendment. BR-GO, BR-MG, BR-MT and BR-PR have only federal entries in this snapshot. The other 23 UFs also use calculated state dates. ES, JP and GB have confirmed entries throughout.

Three country rows have source URLs beyond the README links. FR returns the [metropolitan feed](https://calendrier.api.gouv.fr/jours-feries/metropole.json) behind the DINUM listing. DE also cites the [federal interior ministry](https://www.bmi.bund.de/DE/themen/verfassung/staatliche-symbole/nationale-feiertage/nationale-feiertage-node.html) for calculated dates. CO also cites the [Senate homepage](https://www.secretariasenado.gov.co/) for Ley 2578. Prefer a direct act link when revisiting CO. This audit checked catalog attribution, without revalidating each law.

## First batch proposal

1. **SG 2026–2027, implemented.** The generator reads the [2026](https://data.gov.sg/datasets/d_149b61ad0a22f61c09dc80f2df5bbec8/view) and [2027](https://data.gov.sg/datasets/d_0ba69fc6d56717ff0bf8083c6af3bb84/view) open datasets. Cross-check against the [Ministry of Manpower calendar](https://www.mom.gov.sg/employment-practices/public-holidays) and the [2026](https://www.mom.gov.sg/newsroom/press-releases/2025/0616-public-holidays-for-2026) and [2027](https://www.mom.gov.sg/newsroom/press-releases/2026/0618-public-holidays-for-2027) notices. Cover national dates only. Keep the 11 listed days per year and document the Sunday rest-day assumption for observed Mondays (2026-06-01, 08-10, 11-09 and 2027-02-08). Preserve the original Sundays. Do not infer Monday leave for Saturdays. Test that adding one business day to 2027-02-05 reaches 02-09 and that the half-open interval between those dates counts one business day.
2. **BR and all 27 UFs, 2027, pending publication.** The [MGI ordinance index](https://www.gov.br/gestao/pt-br/acesso-a-informacao/institucional/atos-normativos/2026/2026-portarias) and `go run ./internal/gen -check-holiday-notices` yielded no new applicable schedule. The [Senate order](https://adm.senado.gov.br/normas/ui/pub/normaConsultada?idNorma=14385948) covers only the Senate. Keep 2027 unsupported until MGI publishes. Parameterize [parseBrazil](../internal/gen/holidays.go) by year and source, keeping the 19-entry check and October amendment specific to 2026. Retain optional and partial days only at federal level. Recheck [state rules](../internal/gen/holiday_rules.go), especially BR-RJ Carnival Tuesday, BR-ES Easter plus eight days and BR-SC Sunday observances. Exclude municipal dates. Test the December–January boundary before and after adding coverage.

## Later refreshes

- **JP 2028** — The [Cabinet Office](https://www8.cao.go.jp/chosei/shukujitsu/gaiyou.html) plans publication in February 2027. Refresh the CSV then and distinguish substitutes from Citizen's Holidays.
- **ES 2028** — No nationwide 2028 resolution found. The [2027 BOE annex](https://www.boe.es/buscar/doc.php?id=BOE-A-2026-21254) is already covered. Wait for the next annex and derive the national intersection across all 19 calendars. Exclude local and island-specific dates.
- **GB 2030** — All three [GOV.UK feed](https://www.gov.uk/bank-holidays.json) divisions end in December 2029. Retain separate Scottish and Northern Irish schedules, shared England/Wales dates and the UK-wide intersection.
