# Government websites

The offline catalog provides one reviewed government URL for each of 236
country and territory codes. `Country.GovernmentSites` returns a caller-owned
slice, or nil when no suitable site is recorded. Existing entity JSON and
country lookups are unchanged.

```go
br, _ := choros.ByAlpha2("BR")
for _, site := range br.GovernmentSites() {
    fmt.Println(site.Name, site.URL, site.WikidataID, site.Languages())
}
```

Read `Name` before displaying a link. It says whose site it is. Where no
government-wide portal was selected, the site can belong to a presidency, a
prime minister's office or a cabinet.

`Website.Languages()` returns BCP 47 language tags when explicit language
variants were found during the review. It returns nil when language
information has not been recorded. The current list is partial.

`SecureTransport` indicates that a URL uses HTTPS. It does not report whether
certificate validation succeeds. A listing says who runs a site according to
the cited evidence. It does not certify the site's safety or availability.

## Codes without a website

A country is left out when the only site found belongs to an embassy, a single
ministry or a single agency, or when the site itself is unsuitable.

| Codes | Reason |
| --- | --- |
| AQ | Governed through the [Antarctic Treaty](https://www.ats.aq/e/antarctictreaty.html) system, with no single government. |
| EH | Listed by the UN as a [Non-Self-Governing Territory](https://www.un.org/sites/un2.un.org/files/quick_guide_un_and_decolonization.pdf#page=10) with unresolved status. |
| ER, KH, SY, TV | Only a ministry site was found or verified. |
| LA, NI, TM | Only an agency, gazette or news agency site was verified. |
| NA | Only an embassy site was verified. |
| LY | The government site was a placeholder during the review. |
| HT, UG | The site contained injected spam links during the review. |
| BW | The official portal's certificate fails verification, and no other government site was approved. |

These choices do not express a position on sovereignty or representation.

Some territories have no local government. Their entries name the responsible
agency, council or prefecture, as with BQ, BV, HM and TF. For SH, SJ and UM
the links cover Saint Helena, Svalbard and Wake Atoll respectively. They do
not cover every island grouped under those codes.

## HTTP-only sites

Naenara (KP) at `http://naenara.com.kp/en/` and the Zimbabwe Government Portal
(ZW) at `http://www.zim.gov.zw/` have `SecureTransport: false`. HTTP does not
encrypt requests or responses and does not authenticate the server.

The [American Library Association](https://www.ala.org/aboutala/additional-library-and-information-services-resources-korea)
lists Naenara as an official DPRK website. The Zimbabwe
[Ministry of Foreign Affairs](https://zimfa.gov.zw/index.php/contact/government-directory)
lists the Zimbabwe portal. Its HTTPS host failed certificate validation during
the 2026-12-22 review.

## Review records

- [national.csv](../internal/sites/national.csv) and
  [territories.csv](../internal/sites/territories.csv) hold the published
  selections. `wikidata_id` usually identifies the country or territory. For a
  few entries it identifies the government body.
- [decisions.csv](../internal/sites/decisions.csv) records a decision and its
  evidence for 305 candidates, including approved alternatives that are not
  published.
- [review.csv](../internal/sites/review.csv) records the availability check and
  the kind of evidence for the same URLs.
- [languages.csv](../internal/sites/languages.csv) records language variants.

| Evidence | URLs | Interpretation |
| --- | ---: | --- |
| `directory` | 56 | A public body or library lists the website or domain. |
| `agency-page` | 153 | A separate page describes the portal or office. |
| `footer` | 96 | The destination names a public body. This is a self-reported claim. |

On 2026-12-22, 220 candidates returned HTTP 200 without a recognized challenge
or maintenance screen. The rest showed an interstitial, returned another
status or failed to connect. These are observations from one network, and an
access restriction may be specific to it. Botswana, Lesotho, Algeria and Saint
Vincent and the Grenadines had certificate errors.

## Updating

The following opt-in report checks the published URLs over the network. It
does not send requests to HTTP-only sites. Open the returned pages and look for
redirects, maintenance messages and unexpected content before changing the
records.

```sh
go run docs/government-sites-audit.go > sites-report.csv
```

To add or change a site:

1. Add the URL to `decisions.csv` and `review.csv` with its evidence.
2. Select it in `national.csv` or `territories.csv`. Only approved URLs can be
   selected. To leave a code out, record the reason in `NO_SITE` in the
   [generator](../internal/sites/generate.py).
3. Run `python3 internal/sites/generate.py` with Python 3 and gofmt available.

The generator reads only files in this repository. CI runs it with `--check`
to confirm that `sites_gen.go` is current. Building and using Choros does not
require Python.
