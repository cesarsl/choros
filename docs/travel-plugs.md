# Household plugs and sockets

Use `travel.ByCountry` for the plug types associated with a destination and
`travel.PlugDetails` for the physical features of each plug.

```go
if country, ok := travel.ByCountry("CH"); ok {
    for _, plug := range country.PlugTypes {
        if info, found := travel.PlugDetails(plug); found {
            fmt.Println(info.Type, info.Description)
            for _, v := range info.Variants {
                fmt.Printf("%d pins, grounded=%t, %g A\n", v.Pins, v.Grounded, v.RatedAmps)
            }
        }
    }
}
```

Each variant groups pin count, grounding provision and nominal current.
The list covers selected household designs. For example, Type C describes
the 2.5 A Europlug. Type N includes Brazilian 10 A and 20 A designs and a
16 A design used in South Africa. A country lookup identifies the family
only. It cannot tell you which variant is installed at a particular outlet.

A description of physical fit does not guarantee safe use. Check the actual
socket, grounding, supply voltage and frequency, and appliance ratings.

## Country standards and requirements

`travel.PlugUsages(country)` follows the order of `Info.PlugTypes`. The first
entry has no special priority. An unknown country returns nil. A known
country may have only unknown classifications.

```go
for _, usage := range travel.PlugUsages("BR") {
    if usage.Status == travel.PlugMandatory {
        fmt.Println(usage.Type, usage.Standard, usage.Scope)
        fmt.Println(usage.Authority, usage.Source, usage.VerifiedOn)
    }
}
```

| Status | What the source establishes |
| --- | --- |
| `PlugMandatory` | A rule requires compliance within the scope shown. It can cover a product sold on the market or a particular installation. |
| `PlugStandardized` | A standard describes the design. Whether the standard is mandatory or voluntary remains unspecified. |
| `PlugPermitted` | An authority expressly allows the design in the stated circumstances. |
| `PlugLegacy` | An authority documents continued use of an older installation during a transition. |
| `PlugReported` | A source associates the plug with the destination. Regulatory status remains unverified. |
| `PlugUnknown` | No classification has been verified for this pair. It may still be authorized. |

Read `Scope` together with `Status`. The letters A–O are Choros mappings
to local designs. Authorities often identify them by a standard number
or a diagram. The lookup covers the existing travel list, which can omit
special-purpose designs allowed by national rules. It does not determine
whether a specific product complies or whether an older installation is legal.

- **Brazil** — [Inmetro regulation 90/2022](https://portaliq.mdic.gov.br/busca-aplicada/central-de-consultas/portaria-inmetro-no-902022)
  (DOU, 22 March 2022, section 1, pages 40–43) requires certification of
  household plugs and sockets up to 20 A and 250 V, and conformity with ABNT
  NBR 14136. It covers designs with and without an earth contact and excludes
  adaptors. A correction published on 11 September 2026 concerns flexible
  cables only. The grounded design maps to N.
  [Inmetro also describes two-pin versions](https://www.gov.br/inmetro/pt-br/acesso-a-informacao/perguntas-frequentes/avaliacao-da-conformidade/plugues-e-tomadas/o-plugue-nao-desmontavel-pinos-redondos-nao-macicos-2p-t-2-5a-250v-podem-ser-certificados).
  Neither source establishes the regulatory status of the specific 2.5 A
  Europlug represented by C. Its entry remains unknown.
- **Denmark** — [Danish socket guidance](https://web.archive.org/web/20261109091928/https://www.sik.dk/sites/default/files/2026-05/Vejledning%20til%20markedsf%C3%B8ring%20af%20stikkontakter.pdf#page=2)
  (archived; the agency closed its site in December 2026) describes E, F and K
  designs under DS 60884-2-D1. Each is standardized.
- **South Africa** — [SABS guidance](https://www.sabs.co.za/adaptors-pose-a-danger-to-consumers)
  describes the compact N outlet requirement for new installations and
  allows M outlets alongside it. The requirement concerns the outlet point,
  not a requirement that every appliance use a Type N plug.

The [source catalog](../travel/usage_data.go) includes 299 of 534 entries
across 151 of 244 destinations as of 2026-12-22. `VerifiedOn` records the
source review date. Recheck the linked authority for current compliance
decisions. English scope notes are separate from localized descriptions.

### Coverage review

Run `go run docs/travel-usage-audit.go` to list all remaining gaps.
143 destinations have evidence for every listed type. Of 191 multi-type
destinations, 112 have complete coverage and 79 have gaps. Of their 481
entries, 268 have sources. Across all destinations 235 entries remain unknown.

For a second comparison, export this query as SPARQL results JSON from the
[Wikidata Query Service](https://query.wikidata.org/).

```sparql
SELECT ?item ?code ?plug WHERE {
  ?item wdt:P297 ?code; wdt:P2853 ?plug .
}
```

Run `go run docs/travel-usage-audit.go plugs.json`. The December export
matched 159 destination profiles exactly. Another 18 differed, 45 contained
ambiguous or unmapped plug IDs (shown with a question mark) and 22 had
no matching data. For instance, BS 546 alone cannot distinguish D from M.
The comparison checks [plug family claims](https://www.wikidata.org/wiki/Property:P2853)
and cannot establish national requirements.

For 102 destinations, the entire catalog set also
matched the [World Standards country table](https://www.worldstandards.eu/electricity/plug-voltage-by-country/).
These 184 associations are recorded as `PlugReported`. The comparison uses
the listed plug types and excludes universal-socket compatibility notes.
Electrical Safety First separately lists C/F for
[Bulgaria](https://www.electricalsafetyfirst.org.uk/safety-advice/travel-advice/bulgaria/)
and C/E for [Benin](https://www.electricalsafetyfirst.org.uk/safety-advice/travel-advice/benin/)
and [Saint Barthélemy](https://www.electricalsafetyfirst.org.uk/safety-advice/travel-advice/saint-barthelemy/).
No bulk match changes a regulatory classification. For gaps, check national
regulators and official tourism bodies for primary sources. Cite the specific
document that supports a classification.

Åland visitor information says only
“European-style 2-pin plugs,” which does not distinguish C from F, so both
remain unclassified. In American Samoa, local visitor guidance reports A (most
common) and B (sometimes found); Electrical Safety First also lists F and I,
but those families lack corroboration in the local source and remain
unclassified.
The Maldives now includes Type M under its installation standard; J, K and L
remain unknown. Thailand's A, B, C and O entries now have source classifications.

- **Afghanistan** — [Electrical Safety First](https://www.electricalsafetyfirst.org.uk/safety-advice/travel-advice/afghanistan/)
  lists C and F as associated plug types. This does not establish regulatory
  status or prevalence.
- **Albania** — [Electrical Safety First](https://www.electricalsafetyfirst.org.uk/safety-advice/travel-advice/albania/)
  lists C and F as associated plug types. This does not establish regulatory
  status or prevalence.
- **Aruba** — [Electrical Safety First](https://www.electricalsafetyfirst.org.uk/safety-advice/travel-advice/aruba/)
  lists A, B and F as associated plug types. It does not establish regulatory
  status or prevalence.
- **American Samoa** — The [American Samoa Pocket Guide](https://americansamoapocketguide.com/american-samoa-electrical-outlets-power-plugs)
  reports Type A as most common and Type B as sometimes found. Electrical
  Safety First additionally lists F and I, but those families lack corroboration
  in the local visitor source and remain unclassified here.
- **Barbados** — [Barbados Tourism Marketing Inc.](https://www.visitbarbados.org/plan-your-trip/travel-information)
  describes two flat blades and flat blades with a round grounding pin,
  corresponding to Types A and B. It does not state regulatory status.
- **Andorra** — The [2026 World Congress on Snow, Mountain and Wellness Tourism information note](https://pre-webunwto.s3.eu-west-1.amazonaws.com/s3fs-public/2026-02/GIN%2013CMTNMB_EN.pdf?VersionId=1q0c_T_FfZlDsyULTcvxXhy_I2TDnssj#page=11),
  organized by the Government of Andorra and UN Tourism, lists C and F for
  visitors. It does not state regulatory status.
- **Armenia** — [Visit Yerevan](https://www.visityerevan.am/uinfo/details/20/en/),
  the official city tourism website, lists “C (E)” and F as associated
  socket types for Armenia. It does not state prevalence or regulatory status.
- **Anguilla** — [Electrical Safety First](https://www.electricalsafetyfirst.org.uk/safety-advice/travel-advice/anguilla/)
  lists A and B as associated plug types; prevalence and regulatory status
  are unspecified.
- **Antigua and Barbuda** — The [host government's SIDS4 welcome guide](https://sdgs.un.org/sites/default/files/2024-04/Welcome%20to%20Antigua%20&%20Barbuda%20SIDS4.pdf.pdf#page=3)
  lists A and B as associated plug types; it does not state regulatory status.
- **Argentina** — [Visit Argentina](https://www.argentina.travel/en/news/what-plug-is-used-in-argentina-voltage-and-adapters-for-your-phone),
  the national tourism institute's guide, says Type C sockets may be found in
  some homes or hotels, while Type I remains the official national format.
- **Austria** — A [UNIDO logistical note for Vienna](https://indico.un.org/event/1021666/attachments/24533/69926/SCF-Logistical%20Note.pdf#page=6)
  lists C and F for the city. It does not establish national prevalence or
  regulatory status.
- **Azerbaijan** — [Electrical Safety First](https://www.electricalsafetyfirst.org.uk/safety-advice/travel-advice/azerbaijan/)
  lists C and F as associated plug types. This does not establish regulatory
  status or prevalence.
- **Bangladesh** — The [OBON meeting delegate guide](https://obon-ocean.org/wp-content/uploads/2026/11/OBON_Delegate_Guide_Bangladesh.pdf#page=1)
  says visitors may encounter A, C, D, G and K. This is event travel guidance;
  it does not establish regulatory status or prevalence.
- **Belgium** — [Electrical Safety First](https://www.electricalsafetyfirst.org.uk/safety-advice/travel-advice/belgium/)
  lists C and E as associated plug types. This does not establish regulatory
  status or prevalence.
- **Bhutan** — [ITU regional meeting information](https://www.itu.int/en/ITU-R/seminars/rrs/2018-Asia-Pacific/Documents/RRS-18-AsiaPacific%20%20General%20Info.pdf#page=3)
  calls C and D the most common types and reports G in some hotel rooms.
- **Bosnia and Herzegovina** — [Electrical Safety First](https://www.electricalsafetyfirst.org.uk/safety-advice/travel-advice/bosnia-herzegovina/)
  lists C and F as associated plug types. This does not establish regulatory
  status or prevalence.
- **Burkina Faso** — [Electrical Safety First](https://www.electricalsafetyfirst.org.uk/safety-advice/travel-advice/burkina-faso/)
  lists C and E as associated plug types. This does not establish regulatory
  status or prevalence.
- **Burundi** — [Electrical Safety First](https://www.electricalsafetyfirst.org.uk/safety-advice/travel-advice/burundi/)
  lists C and E as associated plug types. This does not establish regulatory
  status or prevalence.
- **Cambodia** — [ITU regional meeting information](https://www.itu.int/en/ITU-R/seminars/rrs/2017-Asia-Pacific/PublishingImages/Pages/default/RRS-17-AsiaPacific%20General%20Info_Final%20version_20171107.pdf#page=3)
  identifies A, C and G as common and G as the most common. A 2022 [ASEAN
  Summit media advisory](https://web.archive.org/web/20240629131250/https://asean2022.sgp1.digitaloceanspaces.com/november/7153/Media-Advisoy-for-ASEAN-Summit-Final-draft-V1.pdf#page=4)
  also lists the same three families.
- **Maldives** — The [2023 gazetted installation standard](https://www.ura.gov.mv/uploads/Electrical_Installation_Standards_gazetted_bed98dffb8.pdf#page=40)
  requires Type G sockets for loads up to 13 A and specifies BS 546 for loads
  up to 15 A. The 15 A round-pin design maps to Type M. Any other socket must
  conform to IEC 60884, so M is recorded as standardized. World Standards lists
  C and D. J, K and L remain unclassified.
- **China** — The [Shanghai Municipal Government](https://english.shanghai.gov.cn/en-FAQs-StudyinShanghai/20250924/e961a223e45a4adca7969b3f7691132b.html)
  lists A, C and I for China. These are recorded as `PlugReported`.
- **Germany** — [VDE Consumer Protection](https://www.vde.com/topics-en/consumer-protection/power-supply-and-security-when-traveling)
  describes the flat Europlug (Type C) as common alongside the grounded Type F
  system. Type C is documented use, not a separate German socket standard.
- **India** — [NTIPRIT participant information](https://ntiprit.gov.in/uploads/files/ITUAcademy_Information.pdf#page=2)
  lists C, D and M. These are recorded as `PlugReported`.
- **Laos** — The [Lao PDR country information for the 2024 ASEAN Tourism Forum](https://kpl.gov.la/Media/Upload/DailyNews/2024/01/23/New%20Updated%20ATF%20GI.pdf#page=20)
  lists A, C and F. The [2024 ASEAN Mayors Forum programme book](https://www.citiesalliance.org/sites/default/files/2024-09/amf_programme_book.pdf#page=16),
  hosted by Vientiane Capital Administration with UCLG ASPAC, lists and
  illustrates A, B, C, E and F. Together they document all five listed
  families; neither guide establishes regulatory status or relative prevalence.
- **Philippines** — The World Standards country table lists A, B and C. No
  national regulator source has been reviewed.
- **Rwanda** — [World Standards](https://www.worldstandards.eu/electricity/plug-voltage-by-country/rwanda/)
  describes C as the most common plug, E as the historical socket system and F
  as rare. The Rwanda Building Code specifies Type G for appliance connections.
- **Sri Lanka** — The [electricity regulator](https://www.pucsl.gov.lk/single-national-standard-for-plugs-and-socket-outlets-in-sri-lanka-for-non-industrial-applications/)
  identifies G as the national standard and lets existing wiring remain through
  its useful life, no later than 2038. Its [plug guidance](https://www.pucsl.gov.lk/electricity/safety/introduction-of-standards/plug-and-socket/)
  names the 5 A and 15 A round-pin designs, which map to D and M.
- **Switzerland** — The [ESTI market-surveillance FAQ](https://www.esti.admin.ch/de/themen/faq/elektrische-erzeugnisse-marktueberwachung/)
  says appliances marketed in Switzerland must use a Swiss plug, a low-power
  Europlug (max. 2.5 A), or a CEE plug. Type C is recorded as permitted within
  the stated low-power scope; Type J remains the Swiss household standard.
- **Thailand** — The [Tourism Authority](https://www.tourismthailand.org/Articles/plan-your-trip-electricity)
  describes flat-blade and two-round-pin plugs in common outlets. These map
  to A and C. The Government of Thailand's [2026 Annual Meetings visitor
  guide](https://www.am2026thailand.go.th/electrical-info-and-devices) says B
  is supported by hybrid sockets, though becoming less common. These sources
  document A, B, C and O; neither determines the regulatory status of A, B or C.
- **Ethiopia** — [ITU regional meeting information](https://www.itu.int/en/ITU-D/Regional-Presence/Africa/Documents/2023/RDF/RDF-AFR_practical-information.pdf#page=3)
  lists C, E, F and L.
- **Nepal** — The [Nepal Tourism Board](https://trade.ntb.gov.np/faq/)
  reports two-round-pin and three-round-pin sockets. An [FAO participant
  guide](https://www.fao.org/media/docs/statisticslibraries/apcas/apcas_24_inf2_information-note.pdf#page=7)
  identifies C, D and M as commonly used. All three listed families now have
  source classifications.
- **Uruguay** — [Montevideo's official tourism guidance](https://montevideo.gub.uy/tipo/area-tematica/turismo-y-tiempo-libre?page=2)
  lists C, F, I and L for Uruguay.
- **Viet Nam** — A [UN Tourism conference guide](https://pre-webunwto.s3.eu-west-1.amazonaws.com/s3fs-public/2024-12/241120_General%20Info%20Note_1st%20UN%20Tourism%20Conference%20on%20Tourism%20and%20Rural%20Development_%20Viet%20Nam_V4.pdf?VersionId=gC.hbHqhjefoUQx6ma01t2VUpo2LUXDG#page=11)
  prepared with the Ministry of Culture, Sports and Tourism lists A, C and F.
  An [IATA Hanoi guide](https://www.iata.org/contentassets/0772118eec2e40bbba472b862e4f45ec/iata_wsoc_2023_qa.pdf#page=17)
  agrees. The previous B entry is removed from the country mapping.
- **Peru** — The [National Institute of Statistics and Informatics](https://www.inei.gob.pe/media/cuentas-nacionales/3-CursoTaller-InformacionGeneral.pdf#page=4)
  lists A, B, C and L. The catalog now includes L, which was absent from the
  archived IEC country card.

## Physical fit

`travel.SocketDetails` takes the socket type. The result lists standard
physical fits in `Accepts` and cases requiring a variant check in
`VariantDependent`. A missing entry means the catalog makes no claim.
Neither list covers multi-standard outlets or adaptors.

```go
if socket, ok := travel.SocketDetails(travel.PlugJ); ok {
    fmt.Println(socket.Accepts) // [C J]
}
```

The lookup is directional. A J socket accepts a C Europlug. A C socket has
no hole for a J plug’s ground pin. The J and N ground pins have different
offsets, so the catalog omits that pairing in both directions.

| Socket | Why a variant check matters |
| --- | --- |
| A | A polarized blade needs a wide slot. |
| E, F | Check for the grounding contacts of a [hybrid CEE 7/7 plug](https://www.worldstandards.eu/electricity/plugs-and-sockets/e/). |
| H | [Older sockets](https://www.worldstandards.eu/electricity/plugs-and-sockets/h/) have flat slots only. |
| I | The [Australian 15 A design](https://www.worldstandards.eu/electricity/plugs-and-sockets/i/) has a wider ground blade. |
| L | The [10 A and 16 A designs](https://www.worldstandards.eu/electricity/plugs-and-sockets/l/) have different spacing. A C Europlug fits the 10 A socket. |
| N | Pin diameter varies with rating and national design. |

## Localized descriptions

`travel.PlugDescription(travel.PlugJ, "pt-BR")` returns Portuguese text.
The primary language selects English (`en`), Portuguese (`pt`) or Spanish
(`es`). Unsupported languages and unknown plug types return `false`.
`PlugDetails` always includes English. The translations are maintained
separately from CLDR place names.

## Electrical supplies

`travel.ElectricalStandards(country)` returns the original `Info` voltage
and frequency first, then additional documented pairs. The first entry
preserves API behavior and does not indicate which supply is most common.
The following countries have verified alternatives in this release.

| Country | Supplies | Reference |
| --- | --- | --- |
| Brazil | 127 V at 60 Hz, 220 V at 60 Hz | [World Standards by state](https://www.worldstandards.eu/electricity/plug-voltage-by-country/brazil/) |
| Cuba | 110 V at 60 Hz, 220 V at 60 Hz | [Cuba Travel](https://www.cuba.travel/informacion-util/accesorios-para-viajar) |
| Japan | 100 V at 50 Hz, 100 V at 60 Hz | [Japan National Tourism Organization](https://www.japan.travel/en/faq/) |

### Reproduce the comparison

From the repository root, pass a local copy of the archived IEC page.

```sh
go run docs/travel-audit.go "$HOME/Downloads/World plugs.html"
```

The tool runs offline and prints differences without updating the library.
It expects the country card markup in the linked snapshot. The cards list
voltages and frequencies separately, so the comparison checks each set
independently. It cannot establish which pairs occur together.

Of 244 Choros entries, 215 have a matching IEC code. Voltage sets differ
for 29 codes and frequency sets for three. The archive lists only 110 V
for Cuba, where the tourism authority also documents 220 V. The other
differences remain open for local verification.

<details>
<summary>Voltage and frequency differences against the 2025 snapshot</summary>

| Code | Field | Choros | Archived IEC |
| --- | --- | --- | --- |
| BO | V | 230 | 115 230 |
| BZ | V | 110 | 110 220 |
| CU | V | 110 220 | 110 |
| CV | V | 230 | 220 |
| CY | V | 230 | 240 |
| GI | V | 230 | 240 |
| ID | V | 230 | 110 220 |
| IM | V | 230 | 240 |
| IO | V | 240 | 110 |
| IO | Hz | 50 | 60 |
| IR | V | 230 | 220 |
| KP | V | 220 | 110 220 |
| KP | Hz | 60 | 50 60 |
| LR | V | 120 | 120 220 |
| LR | Hz | 60 | 50 60 |
| LT | V | 230 | 220 |
| LY | V | 127 | 127 230 |
| MA | V | 220 | 127 220 |
| MD | V | 230 | 220 |
| MF | V | 230 | 120 220 |
| MG | V | 220 | 127 220 |
| MN | V | 230 | 220 |
| PH | V | 220 | 230 |
| RE | V | 230 | 220 |
| SA | V | 220 | 220 230 |
| SB | V | 230 | 220 |
| TR | V | 230 | 220 |
| TV | V | 240 | 220 |
| UA | V | 230 | 220 |
| UY | V | 220 | 230 |
| YE | V | 230 | 240 |
| ZW | V | 240 | 220 |

</details>

## References

The descriptions summarize the International Electrotechnical Commission’s
[World plugs guide, archived November 28, 2025](https://web.archive.org/web/20251128194156/https://www.iec.ch/world-plugs)
and the [World Standards overview](https://www.worldstandards.eu/electricity/plugs-and-sockets/).
The IEC guide lists 5 A for D and World Standards lists 6 A. Both are
included. Maldives' installation standard references a 15 A BS 546 design
for Type M, while other references rate M at 16 A. Both are included. See
also the detailed references for
[Type J](https://www.worldstandards.eu/electricity/plugs-and-sockets/j/),
[Type M](https://www.worldstandards.eu/electricity/plugs-and-sockets/m/)
and [Type N](https://www.worldstandards.eu/electricity/plugs-and-sockets/n/).

## Country mapping review

Of 215 country and territory codes shared by Choros and the archived IEC
guide, 183 initially had identical plug sets. Reviewing the 32 differences
led to six mapping updates. Later source reviews added Type L to Peru and
replaced Type B with F for Viet Nam. The Maldives, which the archive
omits, gained Type M from its installation standard. **187 now match and 28
differ.** The archive covers 216 codes and Choros covers 244. The comparison used country
card identifiers and unordered plug sets, excluding voltage and frequency.

The [generator input](../internal/gen/supplemental_extra.go) describes common
household plug families. Country lists cannot capture every installation,
special-purpose outlet or regional voltage. The review gives local guidance
priority and uses [World Standards (WS)](https://www.worldstandards.eu/electricity/plug-voltage-by-country/)
and Electrical Safety First (ESF) as travel references. Agreement across
guides can reflect shared sources. Where the evidence is inconclusive,
the previous entry remains in place.

### Updated mappings

| Code | Before | Archived IEC | After | Evidence |
| --- | --- | --- | --- | --- |
| KN | D, G | A, B, D, G | A, B, D, G | [WS](https://www.worldstandards.eu/electricity/plug-voltage-by-country/saint-kitts-and-nevis/) confirms A, B and G. [Power Plugs & Sockets](https://www.power-plugs-sockets.com/cc/saint-kitts-and-nevis/) also lists D, as does IEC. |
| MV | C, D, G, J, K, L | Not listed | C, D, G, J, K, L, M | The [installation standard](https://www.ura.gov.mv/uploads/Electrical_Installation_Standards_gazetted_bed98dffb8.pdf#page=40) specifies BS 546 for loads up to 15 A. |
| OM | C, G | G | G | [WS](https://www.worldstandards.eu/electricity/plug-voltage-by-country/oman/) and [ESF](https://www.electricalsafetyfirst.org.uk/guidance/advice-for-you/when-travelling/travel-adaptor-for-oman/) both identify G alone. |
| PE | A, B, C | A, B, C | A, B, C, L | [INEI](https://www.inei.gob.pe/media/cuentas-nacionales/3-CursoTaller-InformacionGeneral.pdf#page=4) lists A, B, C and L for Peru. |
| QA | D, G | G | G | [Visit Qatar](https://visitqatar.com/intl-en/plan-your-trip/travel-tips) describes UK-style outlets. [ESF](https://www.electricalsafetyfirst.org.uk/guidance/advice-for-you/when-travelling/travel-adaptor-for-qatar/) and WS agree on G. |
| RW | C, J | C, E, F, G | C, E, F, G | [Rwanda’s building rules](https://www.minijust.gov.rw/fileadmin/user_upload/Minijust/Official_gazettes_2/___________2019_Official_Gazettes/____May/Special_of_16.04.2019_Kuzahura_ubucuruzi_Insolvancy___Ibyiciro_inyubako_impushya_kubaka___Imitunganyirize_imijyi_imyubakire.pdf#page=583) specify G. [WS](https://www.worldstandards.eu/electricity/plug-voltage-by-country/rwanda/) documents European types alongside G and agrees with IEC. [ESF](https://www.electricalsafetyfirst.org.uk/guidance/advice-for-you/when-travelling/travel-adaptor-for-rwanda/) still lists C and J. |
| VN | A, C, G | A, B, C | A, C, F | [UN Tourism](https://pre-webunwto.s3.eu-west-1.amazonaws.com/s3fs-public/2024-12/241120_General%20Info%20Note_1st%20UN%20Tourism%20Conference%20on%20Tourism%20and%20Rural%20Development_%20Viet%20Nam_V4.pdf?VersionId=gC.hbHqhjefoUQx6ma01t2VUpo2LUXDG#page=11), [IATA](https://www.iata.org/contentassets/0772118eec2e40bbba472b862e4f45ec/iata_wsoc_2023_qa.pdf#page=17) and [VinUniversity](https://vinuni.edu.vn/wp-content/uploads/2025/04/International-Student-Welcome-Guide.pdf#page=9) list F instead of B. WS and ESF still list B. |
| ZA | C, D, M, N | C, M, N | C, M, N | [WS](https://www.worldstandards.eu/electricity/plug-voltage-by-country/south-africa/) describes D as historical. [ESF](https://www.electricalsafetyfirst.org.uk/guidance/advice-for-you/when-travelling/travel-adaptor-for-south-africa/) and IEC agree on C, M and N. |

### Retained mappings

| Code | Before | Archived IEC | After | Evidence |
| --- | --- | --- | --- | --- |
| AE | G | G, M | G | [Visit Dubai](https://www.visitdubai.com/-/media/Images/pdf/2026/dubai-city-guide-en-2026.pdf#page=10) describes UK-style outlets. |
| AI | A, B | A | A, B | [ESF](https://www.electricalsafetyfirst.org.uk/guidance/advice-for-you/when-travelling/travel-adaptor-for-anguilla/) and WS both include grounded B. |
| AR | C, I | I | C, I | [Visit Argentina](https://www.argentina.travel/en/news/what-plug-is-used-in-argentina-voltage-and-adapters-for-your-phone) identifies I as standard and reports C in some homes and accommodation. |
| BD | A, C, D, G, K | C, D, G, K | A, C, D, G, K | [OBON](https://obon-ocean.org/wp-content/uploads/2026/11/OBON_Delegate_Guide_Bangladesh.pdf#page=1) lists all five. ESF includes A; WS also includes A but lists M instead of K. |
| BT | C, D, G | C, D, F, G, M | C, D, G | [ITU regional meeting information](https://www.itu.int/en/ITU-R/seminars/rrs/2018-Asia-Pacific/Documents/RRS-18-AsiaPacific%20%20General%20Info.pdf#page=3) and [ESF](https://www.electricalsafetyfirst.org.uk/guidance/advice-for-you/when-travelling/travel-adaptor-for-bhutan/) support C, D and G. WS lists M instead of G. The additional F lacks corroboration. |
| CN | A, C, I | A, I | A, C, I | [Shanghai](https://english.shanghai.gov.cn/en-FAQs-StudyinShanghai/20250924/e961a223e45a4adca7969b3f7691132b.html) and [ESF](https://www.electricalsafetyfirst.org.uk/guidance/advice-for-you/when-travelling/travel-adaptor-for-china/) include C alongside A and I. |
| CU | A, B, C, L | A, B | A, B, C, L | [ESF](https://www.electricalsafetyfirst.org.uk/guidance/advice-for-you/when-travelling/travel-adaptor-for-cuba/) includes C and L. WS agrees with the narrower IEC set. |
| ET | C, E, F, L | C, F, L | C, E, F, L | [ITU guidance for Ethiopia](https://www.itu.int/en/ITU-D/Regional-Presence/Africa/Documents/2023/RDF/RDF-AFR_practical-information.pdf#page=3) includes E and L. [ESF](https://www.electricalsafetyfirst.org.uk/guidance/advice-for-you/when-travelling/travel-adaptor-for-ethiopia/) instead lists C, F and G. |
| HK | G | D, G | G | [ESF](https://www.electricalsafetyfirst.org.uk/guidance/advice-for-you/when-travelling/travel-adaptor-for-hong-kong/) and WS identify G for travel. The [Labour Department](https://www.labour.gov.hk/eng/public/os/C/ElectricPlug.pdf#page=7) also describes round-pin variants. |
| IL | C, H | H | C, H | [ESF](https://www.electricalsafetyfirst.org.uk/guidance/advice-for-you/when-travelling/travel-adaptor-for-israel/) and WS include C. |
| IM | G | C, G | G | [WS](https://www.worldstandards.eu/electricity/plug-voltage-by-country/isle-of-man/) identifies G as standard. [ESF](https://www.electricalsafetyfirst.org.uk/guidance/advice-for-you/when-travelling/travel-adaptor-for-isle-of-man/) also lists C. |
| IO | G | A, B | G | Unresolved. The [travel reference](https://www.travel-adaptor.com/countries/plug-adapters/gb/British-Indian-Ocean-Territory.php) reports unknown outlets. Neither set could be verified. |
| JO | C, D, F, G, J | B, C, D, F, G, J | C, D, F, G, J | [ESF](https://www.electricalsafetyfirst.org.uk/guidance/advice-for-you/when-travelling/travel-adaptor-for-jordan/) supports the existing set. WS lists C, F and G. Neither adds B. |
| KW | C, G | C, G, M | C, G | [Ministry wiring rules, §760-1](https://www.mew.gov.kw/media/230lp1h2/regulation-m-e-w-r-1-04-03-14.pdf#page=32) allow round-pin outlets. [WS](https://www.worldstandards.eu/electricity/plug-voltage-by-country/kuwait/) and [ESF](https://www.electricalsafetyfirst.org.uk/guidance/advice-for-you/when-travelling/travel-adaptor-for-kuwait/) list G only. Household prevalence of C and M remains unclear. |
| MF | C, E | C, F | C, E | WS lists C and E for French Saint Martin. |
| MY | G | A, C, G, M | G | [ESF](https://www.electricalsafetyfirst.org.uk/guidance/advice-for-you/when-travelling/travel-adaptor-for-malaysia/) and WS list G. [Malaysia’s Energy Commission](https://www.st.gov.my/what-types-plug-tops-are-permitted-use-malaysia) also permits certain round-pin plugs. Approval alone does not establish outlet prevalence. |
| RE | C, E | E | C, E | WS lists both C and E for Réunion. |
| SG | G | C, G, M | G | [Singapore’s safety office](https://www.consumerproductsafety.gov.sg/consumers/product-safety-tips/home-appliances-furniture-and-indoor-product-safety/types-of-mains-plugs-suitable-for-use-in-singapore/) describes G for most appliances, M for heavy loads and an adaptor for C with three-pin outlets. |
| SR | A, B, C, F | C, F | A, B, C, F | [ESF](https://www.electricalsafetyfirst.org.uk/guidance/advice-for-you/when-travelling/travel-adaptor-for-suriname/) reports both sets. WS lists A and B while IEC lists C and F. |
| TH | A, B, C, O | A, B, C, F, O | A, B, C, O | [ESF](https://www.electricalsafetyfirst.org.uk/guidance/advice-for-you/when-travelling/travel-adaptor-for-thailand/) and WS omit F. |
| TJ | C, F | C, F, I | C, F | [ESF](https://www.electricalsafetyfirst.org.uk/guidance/advice-for-you/when-travelling/travel-adaptor-for-tajikistan/) and WS omit I. |
| UY | C, F, I, L | C, F, L | C, F, I, L | [Visit Argentina’s regional comparison](https://www.argentina.travel/en/news/what-plug-is-used-in-argentina-voltage-and-adapters-for-your-phone) includes I. [ESF](https://www.electricalsafetyfirst.org.uk/guidance/advice-for-you/when-travelling/travel-adaptor-for-uruguay/) and WS omit it. Local prevalence remains uncertain. |
| UZ | C, F | C, I | C, F | [ESF](https://www.electricalsafetyfirst.org.uk/guidance/advice-for-you/when-travelling/travel-adaptor-for-uzbekistan/) and WS agree on F alongside C. |
| VC | G | A, C, E, G, I, K | G | [The tourism ministry](https://web.archive.org/web/2026/https://www.tourism.gov.vc/tourism/index.php/svg-facts/461-electricity) describes UK-style outlets except on Palm Island and Petit St Vincent, which use US-style outlets at a different voltage. |
| VU | I | C, G, I | I | [ESF](https://www.electricalsafetyfirst.org.uk/guidance/advice-for-you/when-travelling/travel-adaptor-for-vanuatu/) and WS list I alone. |
| YE | A, D, G | D, G, M | A, D, G | [ESF](https://www.electricalsafetyfirst.org.uk/guidance/advice-for-you/when-travelling/travel-adaptor-for-yemen/) supports the existing set. WS lists C, D and G. Neither corroborates M. |

The archive alone lists AN (Netherlands Antilles). The 29 codes found
only in Choros are AX, BL, BQ, CC, CW, CX, EH, GG, JE, MH, ML, MP, MV, NF, NU, PF, PM, PN, PS, SH, SJ, SS, SX, TK, VA, VG, WF, XK, YT.
