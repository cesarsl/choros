# Data licenses and attribution

Reviewed 2026-12-21 against the 61 checked-in inputs listed in
`internal/gen/data/MANIFEST.json` and the upstream terms linked below.

The root `LICENSE` applies to Choros-authored code. Bundled datasets and
generated tables may carry the terms of their sources. The Apache-2.0 badge does not
relicense upstream material.

The experimental [Choros Rust crate](https://github.com/tabularium-orbis/choros-rs)
generates its initial country and currency tables from the iso-codes snapshots
below and carries the corresponding LGPL-2.1-or-later license text in its own
repository.

## Snapshot inventory

| Snapshot files | Source and terms | Credit and conditions |
|---|---|---|
| `cldr_*.json` | Unicode CLDR JSON, pinned to commit `7d2b9cb11cec08f4d333ad73209deb3df0711c3b`; [Unicode License v3](https://github.com/unicode-org/cldr-json/blob/7d2b9cb11cec08f4d333ad73209deb3df0711c3b/LICENSE), SPDX `Unicode-3.0` | Include the Unicode copyright and permission notice with the data or associated documentation. The notice is preserved in [LICENSES/Unicode-3.0.txt](../LICENSES/Unicode-3.0.txt). |
| `iso_*.json` | iso-codes 4.20.1, pinned to commit `0fa2d0bfa4a5e7e35c10dc26a892f359f42f22a4`; [LGPL-2.1-or-later](https://sources.debian.org/src/iso-codes/4.20.1-1/REUSE.toml/) | The upstream JSON snapshots are attributed to Dr. Tobias Quathamer. The license text is preserved in [LICENSES/LGPL-2.1-or-later.txt](../LICENSES/LGPL-2.1-or-later.txt). |
| `libphonenumber_*.xml` | Google libphonenumber 9.0.46 source metadata, pinned to commit `48eba20d8b96f304d59d0a0f268949cb68b1103f`; [Apache-2.0](https://github.com/google/libphonenumber/blob/master/LICENSE) | The two XML inputs retain their upstream copyright and license headers. The license text is preserved in [LICENSES/Apache-2.0.txt](../LICENSES/Apache-2.0.txt). |
| `libaddressinput.json` | Google Address Data Service metadata from [the live endpoint](https://chromium-i18n.appspot.com/ssl-address/data); [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) | Credit Google Address Data Service, link the license, and identify Choros's normalized/generated representation as modified. The manifest records the retrieval time and content hash because the endpoint is live. |
| `iana_language_subtags.txt` | IANA Language Subtag Registry; [IANA licensing terms](https://www.iana.org/help/licensing-terms) apply the [CC0 1.0 dedication](https://creativecommons.org/publicdomain/zero/1.0/) to protocol registry data | IANA says the registry data may be freely used for any purpose. Choros keeps the source URL, registry date, and hash for provenance. |
| `tz_backward`, `zone1970.tab` | IANA time zone database, pinned to the recorded tzdb commit; both source files identify themselves as public domain | No attribution condition is stated. The source comments and manifest provenance remain with the snapshots. |

## Holiday snapshots

The dates below are the last Git commit dates that changed each checked-in
snapshot. They show when these bytes changed in Choros, not when an upstream
agency last changed its source.

| Snapshot | Source and terms | Credit and conditions |
|---|---|---|
| `holidays_br.csv` (2026-12-17) | [MGI's 2026 calendar notice](https://www.gov.br/gestao/pt-br/assuntos/noticias/2025/dezembro/confira-o-calendario-oficial-de-feriados-nacionais-e-pontos-facultativos-em-2026/) and [October amendment](https://www.gov.br/gestao/pt-br/assuntos/noticias/2026/outubro/ponto-facultativo-do-dia-do-servidor-publico-sera-transferido-para-30-de-outubro); the pages' footer says site content is under [CC BY-ND 3.0 Unported](https://creativecommons.org/licenses/by-nd/3.0/) | Credit the Ministry of Management and Innovation in Public Services (MGI) and link the sources. This snapshot carries date/name facts, not article prose or images. [Brazilian Copyright Law 9.610/1998, Article 8(IV)-(V)](https://www.planalto.gov.br/ccivil_03/leis/l9610.htm), excludes official acts and common-use information such as calendars from copyright protection. The page's no-derivatives term still applies to its protected prose and other expressive content. |
| `holidays_es.csv` (2026-12-19) | Spain's Official State Gazette notices for [2026](https://www.boe.es/diario_boe/xml.php?id=BOE-A-2025-21667) and [2027](https://www.boe.es/diario_boe/xml.php?id=BOE-A-2026-21254); [BOE reuse terms](https://www.boe.es/informacion/aviso_legal/index.php) | BOE permits commercial and non-commercial reuse, including adaptation and extraction. Credit BOE as the source, identify the CSV as adapted data, and do not imply official status or endorsement. |
| `holidays_fr.csv` (2026-12-17) | [French public holiday API](https://calendrier.api.gouv.fr/jours-feries/metropole.json); Etalab [Licence Ouverte 2.0](https://www.data.gouv.fr/pages/legal/licences/etalab-2-0) | Credit the French government/DINUM, link the source, and state the snapshot update date. Do not imply the result is an official publication or endorsement. |
| `holidays_gb.csv` (2026-12-17) | [GOV.UK bank holidays](https://www.gov.uk/bank-holidays.json); [Open Government Licence v3.0](https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/) | Preserve this attribution: “Contains public sector information licensed under the Open Government Licence v3.0.” |
| `holidays_jp.csv` (2026-12-19) | [Cabinet Office national holidays CSV](https://www8.cao.go.jp/chosei/shukujitsu/syukujitsu.csv); [Public Data Use Terms v1.0 (PDL1.0)](https://www.digital.go.jp/resources/open_data/public_data_license_v1.0) apply by default to Cabinet Office content without a different rights notice | Credit the Cabinet Office and source URL, link PDL1.0, and say Choros processed the data. PDL1.0 allows reuse and adaptation, including commercial use, with attribution and a clear statement that the processed data was changed. |
| `holidays_sg.csv` (2026-12-21) | Singapore Ministry of Manpower public holidays for [2026](https://data.gov.sg/datasets/d_149b61ad0a22f61c09dc80f2df5bbec8/view) and [2027](https://data.gov.sg/datasets/d_0ba69fc6d56717ff0bf8083c6af3bb84/view) via data.gov.sg, [Singapore Open Data Licence v1.0](https://data.gov.sg/open-data-licence) | Credit both annual datasets and include the access date and licence link. Choros moves the observed label into a Boolean field. |
| `holidays_us.csv` (2026-12-17) | [U.S. Office of Personnel Management federal holidays](https://www.opm.gov/policy-data-oversight/pay-leave/federal-holidays/); no separate reuse license is displayed on that page | The U.S. Copyright Act, 17 U.S.C. § 105, makes copyright protection unavailable under U.S. law for works of the U.S. Government. Choros retains OPM as the source; this statement is limited to U.S. copyright law. |

## Suggested attribution

For redistributed snapshots, this document can serve as the linked attribution
record. For licenses that require attribution, include the source-specific
statement below or link to this table:

> Choros bundles data from Unicode CLDR, iso-codes, Google libphonenumber,
> Google Address Data Service, IANA, and government holiday sources. See
> [Data licenses and attribution](data-licenses.md) for source links,
> license terms, and update dates.

Suggested source-specific statements:

- Address data: “Address metadata from Google Address Data Service, licensed
  under CC BY 4.0; normalized and adapted by Choros.”
- Spain: “Based on data from the Agencia Estatal Boletín Oficial del Estado;
  adapted by Choros from the linked source.”
- France: “French public holiday data from DINUM, via calendrier.api.gouv.fr;
  adapted by Choros. Snapshot changed 2026-12-17.”
- Japan: “Source: Cabinet Office, Government of Japan. Processed and adapted
  by Choros under PDL1.0. Snapshot changed 2026-12-19.”
- Singapore — Contains information from the Ministry of Manpower’s Public Holidays
  for 2026 and Public Holidays for 2027, accessed on 2026-12-21 from
  [data.gov.sg](https://data.gov.sg/) under the
  [Singapore Open Data Licence v1.0](https://data.gov.sg/open-data-licence).
- UK: “Contains public sector information licensed under the Open Government
  Licence v3.0. Adapted by Choros from GOV.UK. Snapshot changed 2026-12-17.”

Retain all license and copyright notices that accompany the relevant source
files.

## Government websites

The files in [internal/sites](../internal/sites) are curated by the project and
are separate from the snapshot manifest. Candidate URLs and organization IDs
came from [Wikidata](https://www.wikidata.org/wiki/Wikidata:Licensing) (CC0-1.0).
Names, selections and review notes are project-authored. The linked pages are
cited as evidence and are not bundled.

## Wikidata group names

`internal/gen/data/wikidata_group_names.json` holds 399 labels for 21 groups
that CLDR does not name. Labels cover 23 locales, and es-419 uses its es
fallback. The labels come from [Wikidata](https://www.wikidata.org/wiki/Wikidata:Licensing)
(CC0-1.0), retrieved 2026-12-23. Labels were selected in review but not edited.
Labels rejected in review are not in the file. Each group records its Wikidata
item and revision. This file was added after the review dated above.

## Calculated holiday rules

The holiday generator also contains project-authored recurring and regional
rules. Their legislation and publication references are listed in
[internal/gen/holiday_rules.go](../internal/gen/holiday_rules.go). These URLs
are provenance for the facts and rule choices; Choros does not bundle the
referenced legal documents. The source documents have publisher-specific terms,
so do not copy their prose, tables, or graphics without checking the relevant
terms. This inventory does not assign one license to every cited government
page.

## Maintenance

When adding or changing a data source, update this inventory alongside the
manifest. Record the exact source URL, source revision or retrieval date,
license version, and any required attribution or change statement. Recheck the
terms if a source endpoint or publisher changes.
