package travel

import (
	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/internal/lazy"
)

// These dates identify a review batch. Add a new date for later reviews.
const reviewDec2026 = "2026-12-22"

const (
	afghanistanESFGuide   = "https://www.electricalsafetyfirst.org.uk/safety-advice/travel-advice/afghanistan/"
	albaniaESFGuide       = "https://www.electricalsafetyfirst.org.uk/safety-advice/travel-advice/albania/"
	andorraCongressGuide  = "https://pre-webunwto.s3.eu-west-1.amazonaws.com/s3fs-public/2026-02/GIN%2013CMTNMB_EN.pdf?VersionId=1q0c_T_FfZlDsyULTcvxXhy_I2TDnssj#page=11"
	americanSamoaGuide    = "https://americansamoapocketguide.com/american-samoa-electrical-outlets-power-plugs"
	armeniaTourismGuide   = "https://www.visityerevan.am/uinfo/details/20/en/"
	arubaESFGuide         = "https://www.electricalsafetyfirst.org.uk/safety-advice/travel-advice/aruba/"
	azerbaijanESFGuide    = "https://www.electricalsafetyfirst.org.uk/safety-advice/travel-advice/azerbaijan/"
	barbadosTourismGuide  = "https://www.visitbarbados.org/plan-your-trip/travel-information"
	belgiumESFGuide       = "https://www.electricalsafetyfirst.org.uk/safety-advice/travel-advice/belgium/"
	austriaUNIDOGuide     = "https://indico.un.org/event/1021666/attachments/24533/69926/SCF-Logistical%20Note.pdf#page=6"
	anguillaESFGuide      = "https://www.electricalsafetyfirst.org.uk/safety-advice/travel-advice/anguilla/"
	antiguaUNGuide        = "https://digitallibrary.un.org/record/4048529/files/A_CONF.223_2024_INF_1_Rev.1-EN.pdf#page=20"
	argentinaTourismGuide = "https://www.argentina.travel/en/news/what-plug-is-used-in-argentina-voltage-and-adapters-for-your-phone"
	burkinaESFGuide       = "https://www.electricalsafetyfirst.org.uk/safety-advice/travel-advice/burkina-faso/"
	bosniaESFGuide        = "https://www.electricalsafetyfirst.org.uk/safety-advice/travel-advice/bosnia-herzegovina/"
	burundiESFGuide       = "https://www.electricalsafetyfirst.org.uk/safety-advice/travel-advice/burundi/"
	bangladeshOBONGuide   = "https://obon-ocean.org/wp-content/uploads/2026/11/OBON_Delegate_Guide_Bangladesh.pdf#page=1"
	bhutanPowerGuide      = "https://www.itu.int/en/ITU-R/seminars/rrs/2018-Asia-Pacific/Documents/RRS-18-AsiaPacific%20%20General%20Info.pdf#page=3"
	cambodiaPowerGuide    = "https://www.itu.int/en/ITU-R/seminars/rrs/2017-Asia-Pacific/PublishingImages/Pages/default/RRS-17-AsiaPacific%20General%20Info_Final%20version_20171107.pdf#page=3"
	chinaPowerGuide       = "https://english.shanghai.gov.cn/en-FAQs-StudyinShanghai/20250924/e961a223e45a4adca7969b3f7691132b.html"
	// The publisher closed sik.dk in December 2026, so this links to an archived copy.
	danishSockets        = "https://web.archive.org/web/20261109091928/https://www.sik.dk/sites/default/files/2026-05/Vejledning%20til%20markedsf%C3%B8ring%20af%20stikkontakter.pdf#page=2"
	ethiopiaPowerGuide   = "https://www.itu.int/en/ITU-D/Regional-Presence/Africa/Documents/2023/RDF/RDF-AFR_practical-information.pdf#page=3"
	germanVDEGuide       = "https://www.vde.com/topics-en/consumer-protection/power-supply-and-security-when-traveling"
	indiaPowerGuide      = "https://ntiprit.gov.in/uploads/files/ITUAcademy_Information.pdf#page=2"
	laosAMFGuide         = "https://www.citiesalliance.org/sites/default/files/2024-09/amf_programme_book.pdf#page=16"
	laosPowerGuide       = "https://kpl.gov.la/Media/Upload/DailyNews/2024/01/23/New%20Updated%20ATF%20GI.pdf#page=20"
	maldivesInstallation = "https://www.ura.gov.mv/uploads/Electrical_Installation_Standards_gazetted_bed98dffb8.pdf#page=40"
	maldivesMajlisGuide  = "https://majlis.gov.mv/storage/downloads/aZk621BK7ybkS1OX1SX8AfAJ7tfF9OxJnIfNu67o.pdf#page=16"
	nepalFAOGuide        = "https://www.fao.org/media/docs/statisticslibraries/apcas/apcas_24_inf2_information-note.pdf#page=7"
	nepalTourismGuide    = "https://trade.ntb.gov.np/faq/"
	peruPowerGuide       = "https://www.inei.gob.pe/media/cuentas-nacionales/3-CursoTaller-InformacionGeneral.pdf#page=4"
	philippinesBooth     = "https://www.tpb.gov.ph/wp-content/uploads/2025/08/TPB-RFQ_2025-06-180-Booth-for-ITB-Asia-2025.pdf#page=2"
	rwandaWorldStandards = "https://www.worldstandards.eu/electricity/plug-voltage-by-country/rwanda/"
	swissESTIFaq         = "https://www.esti.admin.ch/de/themen/faq/elektrische-erzeugnisse-marktueberwachung/"
	thailandPowerGuide   = "https://www.tourismthailand.org/Articles/plan-your-trip-electricity"
	thailandGovGuide     = "https://www.am2026thailand.go.th/electrical-info-and-devices"
	uruguayTourismGuide  = "https://montevideo.gub.uy/tipo/area-tematica/turismo-y-tiempo-libre?page=2"
	usPlugDimensions     = "https://www.govinfo.gov/content/pkg/FR-2016-12-12/pdf/2016-28972.pdf#page=4"
	vietnamTourismGuide  = "https://pre-webunwto.s3.eu-west-1.amazonaws.com/s3fs-public/2024-12/241120_General%20Info%20Note_1st%20UN%20Tourism%20Conference%20on%20Tourism%20and%20Rural%20Development_%20Viet%20Nam_V4.pdf?VersionId=gC.hbHqhjefoUQx6ma01t2VUpo2LUXDG#page=11"
	southAfricanSockets  = "https://www.sabs.co.za/adaptors-pose-a-danger-to-consumers"
	sriLankanSockets     = "https://www.pucsl.gov.lk/single-national-standard-for-plugs-and-socket-outlets-in-sri-lanka-for-non-industrial-applications/"
	sriLankanPlugFAQ     = "https://www.pucsl.gov.lk/electricity/safety/introduction-of-standards/plug-and-socket/"
)

func reportedPlugUsage(scope, authority, source string) PlugUsage {
	return PlugUsage{
		Status:     PlugReported,
		Scope:      scope,
		Authority:  authority,
		Source:     source,
		VerifiedOn: reviewDec2026,
	}
}

// Keep reviewed letters explicit so future catalog additions remain unknown.
func travelGuide(types, authority, source string) map[PlugType]PlugUsage {
	entries := make(map[PlugType]PlugUsage, len(types))
	for _, letter := range types {
		entries[PlugType(string(letter))] = reportedPlugUsage(
			"Listed for this destination in a travel reference. Prevalence and regulatory status are unspecified.",
			authority, source)
	}
	return entries
}

// These country rows were cross-checked against Wikidata P2853.
func worldStandards(types string) map[PlugType]PlugUsage {
	return travelGuide(types, "World Standards", "https://www.worldstandards.eu/electricity/plug-voltage-by-country/")
}

// Use a country-specific source for each classification. Matching geometry,
// compatibility and an IEC country listing alone do not establish legal status.
var usageEvidence = lazy.Value[map[choros.Alpha2]map[PlugType]PlugUsage]{Build: func() map[choros.Alpha2]map[PlugType]PlugUsage {
	return map[choros.Alpha2]map[PlugType]PlugUsage{
		"AD": {
			PlugC: reportedPlugUsage(
				"The 2026 Andorra tourism congress information note lists Types C and F for visitors; it does not state regulatory status.",
				"Government of Andorra / UN Tourism", andorraCongressGuide),
			PlugF: reportedPlugUsage(
				"The 2026 Andorra tourism congress information note lists Types C and F for visitors; it does not state regulatory status.",
				"Government of Andorra / UN Tourism", andorraCongressGuide),
		},
		"AF": {
			PlugC: reportedPlugUsage(
				"Electrical Safety First lists Type C as an associated plug type for Afghanistan; prevalence and regulatory status are unspecified.",
				"Electrical Safety First", afghanistanESFGuide),
			PlugF: reportedPlugUsage(
				"Electrical Safety First lists Type F as an associated plug type for Afghanistan; prevalence and regulatory status are unspecified.",
				"Electrical Safety First", afghanistanESFGuide),
		},
		"AG": {
			PlugA: reportedPlugUsage(
				"The UN SIDS4 conference information note lists Type A plugs and sockets in Antigua and Barbuda; it does not state regulatory status.",
				"United Nations SIDS4 conference information note", antiguaUNGuide),
			PlugB: reportedPlugUsage(
				"The UN SIDS4 conference information note lists Type B plugs and sockets in Antigua and Barbuda; it does not state regulatory status.",
				"United Nations SIDS4 conference information note", antiguaUNGuide),
		},
		"AI": {
			PlugA: reportedPlugUsage(
				"Electrical Safety First lists Type A as an associated plug type for Anguilla; prevalence and regulatory status are unspecified.",
				"Electrical Safety First", anguillaESFGuide),
			PlugB: reportedPlugUsage(
				"Electrical Safety First lists Type B as an associated plug type for Anguilla; prevalence and regulatory status are unspecified.",
				"Electrical Safety First", anguillaESFGuide),
		},
		"AL": {
			PlugC: reportedPlugUsage(
				"Electrical Safety First lists Type C as an associated plug type for Albania; prevalence and regulatory status are unspecified.",
				"Electrical Safety First", albaniaESFGuide),
			PlugF: reportedPlugUsage(
				"Electrical Safety First lists Type F as an associated plug type for Albania; prevalence and regulatory status are unspecified.",
				"Electrical Safety First", albaniaESFGuide),
		},
		"AM": {
			PlugC: reportedPlugUsage(
				"The official Yerevan tourism website lists Type C (shown as “C (E)”) as an associated socket type in Armenia; prevalence and regulatory status are unspecified.",
				"Visit Yerevan, official tourism website of Yerevan city", armeniaTourismGuide),
			PlugF: reportedPlugUsage(
				"The official Yerevan tourism website lists Type F as an associated socket type in Armenia; prevalence and regulatory status are unspecified.",
				"Visit Yerevan, official tourism website of Yerevan city", armeniaTourismGuide),
		},
		"AR": {
			PlugC: reportedPlugUsage(
				"The 2025 Visit Argentina guide says Type C sockets may be found in some homes or hotels; availability varies and Type C is not the official national format.",
				"Instituto Nacional de Promoción Turística", argentinaTourismGuide),
			PlugI: {
				Status:     PlugStandardized,
				Standard:   "IRAM 2073",
				Scope:      "Grounded two-pole plugs up to 20 A under Disposición 2/2025, which also accepts IEC TR 60083 formats and requires a label on certain equipment supplied with other plugs.",
				Authority:  "Ministerio de Economía",
				VerifiedOn: reviewDec2026,
				Source:     "https://www.argentina.gob.ar/normativa/nacional/disposici%C3%B3n-2-2025-411765/texto",
			},
		},
		"AS": {
			PlugA: reportedPlugUsage(
				"The American Samoa Pocket Guide reports Type A and says it is the most common type; this is visitor guidance and does not establish regulatory status.",
				"American Samoa Pocket Guide", americanSamoaGuide),
			PlugB: reportedPlugUsage(
				"The American Samoa Pocket Guide reports that Type B is sometimes found; this is visitor guidance and does not establish regulatory status.",
				"American Samoa Pocket Guide", americanSamoaGuide),
		},
		"AT": {
			PlugC: reportedPlugUsage(
				"A UNIDO logistical note for Vienna lists Type C among plugs used there; it does not state national prevalence or regulatory status.",
				"United Nations Industrial Development Organization", austriaUNIDOGuide),
			PlugF: reportedPlugUsage(
				"A UNIDO logistical note for Vienna lists Type F among plugs used there; it does not state national prevalence or regulatory status.",
				"United Nations Industrial Development Organization", austriaUNIDOGuide),
		},
		"AU": {
			PlugI: {
				Status:     PlugStandardized,
				Standard:   "AS/NZS 3112",
				Scope:      "Flat-pin plugs and socket outlets.",
				Authority:  "Standards Australia",
				VerifiedOn: reviewDec2026,
				Source:     "https://www.standards.org.au/standards-catalogue/standard-details?designation=as-nzs-3112-2025",
			},
		},
		"AW": {
			PlugA: reportedPlugUsage(
				"Electrical Safety First lists Type A as an associated plug type for Aruba; prevalence and regulatory status are unspecified.",
				"Electrical Safety First", arubaESFGuide),
			PlugB: reportedPlugUsage(
				"Electrical Safety First lists Type B as an associated plug type for Aruba; prevalence and regulatory status are unspecified.",
				"Electrical Safety First", arubaESFGuide),
			PlugF: reportedPlugUsage(
				"Electrical Safety First lists Type F as an associated plug type for Aruba; prevalence and regulatory status are unspecified.",
				"Electrical Safety First", arubaESFGuide),
		},
		"AZ": {
			PlugC: reportedPlugUsage(
				"Electrical Safety First lists Type C as an associated plug type for Azerbaijan; prevalence and regulatory status are unspecified.",
				"Electrical Safety First", azerbaijanESFGuide),
			PlugF: reportedPlugUsage(
				"Electrical Safety First lists Type F as an associated plug type for Azerbaijan; prevalence and regulatory status are unspecified.",
				"Electrical Safety First", azerbaijanESFGuide),
		},
		"BA": {
			PlugC: reportedPlugUsage(
				"Electrical Safety First lists Type C as an associated plug type for Bosnia and Herzegovina; prevalence and regulatory status are unspecified.",
				"Electrical Safety First", bosniaESFGuide),
			PlugF: reportedPlugUsage(
				"Electrical Safety First lists Type F as an associated plug type for Bosnia and Herzegovina; prevalence and regulatory status are unspecified.",
				"Electrical Safety First", bosniaESFGuide),
		},
		"BB": {
			PlugA: reportedPlugUsage(
				"Barbados Tourism Marketing Inc. describes two flat blades as a standard plug type; this corresponds to Type A. It does not state regulatory status.",
				"Barbados Tourism Marketing Inc.", barbadosTourismGuide),
			PlugB: reportedPlugUsage(
				"Barbados Tourism Marketing Inc. describes flat blades with a round grounding pin as a standard plug type; this corresponds to Type B. It does not state regulatory status.",
				"Barbados Tourism Marketing Inc.", barbadosTourismGuide),
		},
		"BD": {
			PlugA: reportedPlugUsage(
				"The OBON meeting delegate guide says visitors may encounter Type A; this is event travel guidance and does not establish prevalence or regulatory status.",
				"Ocean Biomolecular Observing Network", bangladeshOBONGuide),
			PlugC: reportedPlugUsage(
				"The OBON meeting delegate guide says visitors may encounter Type C; this is event travel guidance and does not establish prevalence or regulatory status.",
				"Ocean Biomolecular Observing Network", bangladeshOBONGuide),
			PlugD: reportedPlugUsage(
				"The OBON meeting delegate guide says visitors may encounter Type D; this is event travel guidance and does not establish prevalence or regulatory status.",
				"Ocean Biomolecular Observing Network", bangladeshOBONGuide),
			PlugG: reportedPlugUsage(
				"The OBON meeting delegate guide says visitors may encounter Type G; this is event travel guidance and does not establish prevalence or regulatory status.",
				"Ocean Biomolecular Observing Network", bangladeshOBONGuide),
			PlugK: reportedPlugUsage(
				"The OBON meeting delegate guide says visitors may encounter Type K; this is event travel guidance and does not establish prevalence or regulatory status.",
				"Ocean Biomolecular Observing Network", bangladeshOBONGuide),
		},
		"BE": {
			PlugC: reportedPlugUsage(
				"Electrical Safety First lists Type C as an associated plug type for Belgium; prevalence and regulatory status are unspecified.",
				"Electrical Safety First", belgiumESFGuide),
			PlugE: reportedPlugUsage(
				"Electrical Safety First lists Type E as an associated plug type for Belgium; prevalence and regulatory status are unspecified.",
				"Electrical Safety First", belgiumESFGuide),
		},
		"BF": {
			PlugC: reportedPlugUsage(
				"Electrical Safety First lists Type C as an associated plug type for Burkina Faso; prevalence and regulatory status are unspecified.",
				"Electrical Safety First", burkinaESFGuide),
			PlugE: reportedPlugUsage(
				"Electrical Safety First lists Type E as an associated plug type for Burkina Faso; prevalence and regulatory status are unspecified.",
				"Electrical Safety First", burkinaESFGuide),
		},
		"BG": travelGuide("CF", "Electrical Safety First", "https://www.electricalsafetyfirst.org.uk/safety-advice/travel-advice/bulgaria/"),
		"BH": worldStandards("G"),
		"BI": {
			PlugC: reportedPlugUsage(
				"Electrical Safety First lists Type C as an associated plug type for Burundi; prevalence and regulatory status are unspecified.",
				"Electrical Safety First", burundiESFGuide),
			PlugE: reportedPlugUsage(
				"Electrical Safety First lists Type E as an associated plug type for Burundi; prevalence and regulatory status are unspecified.",
				"Electrical Safety First", burundiESFGuide),
		},
		"BJ": travelGuide("CE", "Electrical Safety First", "https://www.electricalsafetyfirst.org.uk/safety-advice/travel-advice/benin/"),
		"BL": travelGuide("CE", "Electrical Safety First", "https://www.electricalsafetyfirst.org.uk/safety-advice/travel-advice/saint-barthelemy/"),
		"BM": worldStandards("AB"),
		"BN": worldStandards("G"),
		"BR": {
			PlugN: {
				Status:     PlugMandatory,
				Standard:   "ABNT NBR 14136",
				Scope:      "Grounded household plugs and sockets under Portaria Inmetro 90/2022. The standard also covers two-pin designs.",
				Authority:  "Inmetro",
				VerifiedOn: reviewDec2026,
				Source:     "https://portaliq.mdic.gov.br/busca-aplicada/central-de-consultas/portaria-inmetro-no-902022",
			},
		},
		"BS": worldStandards("AB"),
		"BT": {
			PlugC: reportedPlugUsage(
				"Described as one of the most common plug types in Bhutan in ITU regional meeting information.",
				"International Telecommunication Union", bhutanPowerGuide),
			PlugD: reportedPlugUsage(
				"Described as one of the most common plug types in Bhutan in ITU regional meeting information.",
				"International Telecommunication Union", bhutanPowerGuide),
			PlugG: reportedPlugUsage(
				"Reported in some hotel rooms in Bhutan; the source does not estimate wider prevalence.",
				"International Telecommunication Union", bhutanPowerGuide),
		},
		"BY": worldStandards("CF"),
		"CA": worldStandards("AB"),
		"CF": worldStandards("CE"),
		"CG": worldStandards("CE"),
		"CH": {
			PlugC: {
				Status:     PlugPermitted,
				Standard:   "Europlug",
				Scope:      "Electrical appliances marketed in Switzerland may use a Europlug for low-power applications up to 2.5 A (line and neutral).",
				Authority:  "Federal Inspectorate for Heavy Current Installations (ESTI)",
				VerifiedOn: reviewDec2026,
				Source:     swissESTIFaq,
			},
			PlugJ: {
				Status:     PlugStandardized,
				Standard:   "SN 441011",
				Scope:      "Swiss household plugs and socket outlets.",
				Authority:  "ESTI",
				VerifiedOn: reviewDec2026,
				Source:     "https://www.esti.admin.ch/en/topics/electrical-products/swiss-household-plug-and-socket-system-as-per-sn-441011",
			},
		},
		"CI": worldStandards("CE"),
		"CK": worldStandards("I"),
		"CL": worldStandards("CL"),
		"CM": worldStandards("CE"),
		"CN": {
			PlugA: reportedPlugUsage(
				"Two parallel flat-blade plug family listed for use in China.",
				"Shanghai Municipal Government", chinaPowerGuide),
			PlugC: reportedPlugUsage(
				"Two-round-pin plug family listed for use in China.",
				"Shanghai Municipal Government", chinaPowerGuide),
			PlugI: reportedPlugUsage(
				"Angled flat-pin plug family listed for use in China.",
				"Shanghai Municipal Government", chinaPowerGuide),
		},
		"CO": worldStandards("AB"),
		"CR": worldStandards("AB"),
		"CV": worldStandards("CF"),
		"CW": worldStandards("AB"),
		"CY": worldStandards("G"),
		"CZ": worldStandards("CE"),
		"DE": {
			PlugC: reportedPlugUsage(
				"VDE identifies the flat Europlug (Type C) as common in Germany; it does not establish a separate German Type C socket standard.",
				"VDE Consumer Protection", germanVDEGuide),
			PlugF: {
				Status:     PlugStandardized,
				Standard:   "DIN 49440-1",
				Scope:      "Two-pole 16 A, 250 V socket outlets with earthing contact. VDE identifies Type F (Schuko) as the common German design.",
				Authority:  "DIN",
				VerifiedOn: reviewDec2026,
				Source:     "https://www.dinmedia.de/de/norm/din-49440-1/79246918",
			},
		},
		"DJ": worldStandards("CE"),
		"DK": {
			PlugE: {
				Status:     PlugStandardized,
				Standard:   "DS 60884-2-D1",
				Scope:      "One of three main household designs covered by the standard, with a projecting earth pin.",
				Authority:  "Erhvervsstyrelsen, formerly Sikkerhedsstyrelsen",
				Source:     danishSockets,
				VerifiedOn: reviewDec2026,
			},
			PlugF: {
				Status:     PlugStandardized,
				Standard:   "DS 60884-2-D1",
				Scope:      "One of three main household designs covered by the standard, with side earth contacts.",
				Authority:  "Erhvervsstyrelsen, formerly Sikkerhedsstyrelsen",
				Source:     danishSockets,
				VerifiedOn: reviewDec2026,
			},
			PlugK: {
				Status:     PlugStandardized,
				Standard:   "DS 60884-2-D1",
				Scope:      "One of three main household designs covered by the standard, the usual Danish socket.",
				Authority:  "Erhvervsstyrelsen, formerly Sikkerhedsstyrelsen",
				Source:     danishSockets,
				VerifiedOn: reviewDec2026,
			},
		},
		"DO": worldStandards("AB"),
		"EC": worldStandards("AB"),
		"EE": worldStandards("CF"),
		"EG": worldStandards("CF"),
		"ES": {
			PlugF: {
				Status:     PlugMandatory,
				Standard:   "UNE 20315 C2a",
				Scope:      "Fixed 16 A two-pole earthed outlets in dwellings under ITC-BT-25, table 1, note 7.",
				Authority:  "Boletín Oficial del Estado",
				VerifiedOn: reviewDec2026,
				Source:     "https://www.boe.es/buscar/act.php?id=BOE-A-2002-18099",
			},
		},
		"ET": {
			PlugC: reportedPlugUsage(
				"Listed in ITU regional meeting information for Ethiopia.",
				"International Telecommunication Union", ethiopiaPowerGuide),
			PlugE: reportedPlugUsage(
				"Listed in ITU regional meeting information for Ethiopia.",
				"International Telecommunication Union", ethiopiaPowerGuide),
			PlugF: reportedPlugUsage(
				"Listed in ITU regional meeting information for Ethiopia.",
				"International Telecommunication Union", ethiopiaPowerGuide),
			PlugL: reportedPlugUsage(
				"Listed in ITU regional meeting information for Ethiopia.",
				"International Telecommunication Union", ethiopiaPowerGuide),
		},
		"FI": worldStandards("CF"),
		"FJ": worldStandards("I"),
		"FK": worldStandards("G"),
		"FM": worldStandards("AB"),
		"FR": {
			PlugE: {
				Status:     PlugStandardized,
				Standard:   "NF C 61-314",
				Scope:      "French 6 A and 16 A, 250 V household systems. Type E is the grounded 16 A design.",
				Authority:  "AFNOR",
				VerifiedOn: reviewDec2026,
				Source:     "https://www.boutique.afnor.org/fr-fr/norme/nf-c61314/prises-de-courant-pour-usages-domestiques-et-analogues-systemes-6-a-250-v-e/fa186281/58972",
			},
		},
		"GB": {
			PlugG: {
				Status:     PlugStandardized,
				Standard:   "BS 1363-1",
				Scope:      "13 A fused plugs.",
				Authority:  "British Standards Institution",
				VerifiedOn: reviewDec2026,
				Source:     "https://knowledge.bsigroup.com/products/13-a-plugs-socket-outlets-adaptors-and-connection-units-rewirable-and-non-rewirable-13-a-fused-plugs-specification",
			},
		},
		"GD": worldStandards("G"),
		"GE": worldStandards("CF"),
		"GM": worldStandards("G"),
		"GQ": worldStandards("CE"),
		"GR": worldStandards("CF"),
		"GT": worldStandards("AB"),
		"GU": worldStandards("AB"),
		"HK": {
			PlugG: {
				Status:     PlugPermitted,
				Standard:   "BS 1363-1",
				Scope:      "13 A rectangular-pin household plugs. Other designs are also permitted.",
				Authority:  "Electrical and Mechanical Services Department",
				VerifiedOn: reviewDec2026,
				Source:     "https://www.emsd.gov.hk/filemanager/en/content_444/GN-ElectricalProductsSafetyRegulation2019.pdf#page=88",
			},
		},
		"HN": worldStandards("AB"),
		"HR": worldStandards("CF"),
		"HT": worldStandards("AB"),
		"HU": worldStandards("CF"),
		"ID": worldStandards("CF"),
		"IE": worldStandards("G"),
		"IM": worldStandards("G"),
		"IN": {
			PlugC: reportedPlugUsage(
				"Listed among plugs used in India in official ITU Academy participant information.",
				"NTIPRIT / ITU Academy", indiaPowerGuide),
			PlugD: reportedPlugUsage(
				"Listed among plugs used in India in official ITU Academy participant information.",
				"NTIPRIT / ITU Academy", indiaPowerGuide),
			PlugM: reportedPlugUsage(
				"Listed among plugs used in India in official ITU Academy participant information.",
				"NTIPRIT / ITU Academy", indiaPowerGuide),
		},
		"IR": worldStandards("CF"),
		"IS": worldStandards("CF"),
		"IT": worldStandards("CFL"),
		"JE": worldStandards("G"),
		"JM": worldStandards("AB"),
		"JP": {
			PlugA: {
				Status:     PlugReported,
				Scope:      "Named as the outlet type in national travel guidance.",
				Authority:  "Japan National Tourism Organization",
				VerifiedOn: reviewDec2026,
				Source:     "https://www.japan.travel/en/faq/",
			},
		},
		"KE": worldStandards("G"),
		"KG": worldStandards("CF"),
		"KH": {
			PlugA: reportedPlugUsage(
				"Identified as one of the most common plug types in Cambodia in ITU regional meeting information.",
				"International Telecommunication Union", cambodiaPowerGuide),
			PlugC: reportedPlugUsage(
				"Identified as one of the most common plug types in Cambodia in ITU regional meeting information.",
				"International Telecommunication Union", cambodiaPowerGuide),
			PlugG: reportedPlugUsage(
				"Identified as the most common plug type in Cambodia in ITU regional meeting information.",
				"International Telecommunication Union", cambodiaPowerGuide),
		},
		"KI": worldStandards("I"),
		"KM": worldStandards("CE"),
		"KR": worldStandards("CF"),
		"KY": worldStandards("AB"),
		"KZ": worldStandards("CF"),
		"LA": {
			PlugA: reportedPlugUsage(
				"Listed among plug types in the Lao PDR country information for the 2024 ASEAN Tourism Forum; regulatory status is unspecified.",
				"Ministry of Information, Culture and Tourism of the Lao PDR", laosPowerGuide),
			PlugB: reportedPlugUsage(
				"Listed with a socket illustration in participant information for the 2024 ASEAN Mayors Forum in Vientiane; prevalence and regulatory status are unspecified.",
				"Vientiane Capital Administration / UCLG ASPAC", laosAMFGuide),
			PlugC: reportedPlugUsage(
				"Listed among plug types in the Lao PDR country information for the 2024 ASEAN Tourism Forum; regulatory status is unspecified.",
				"Ministry of Information, Culture and Tourism of the Lao PDR", laosPowerGuide),
			PlugE: reportedPlugUsage(
				"Listed with a socket illustration in participant information for the 2024 ASEAN Mayors Forum in Vientiane; prevalence and regulatory status are unspecified.",
				"Vientiane Capital Administration / UCLG ASPAC", laosAMFGuide),
			PlugF: reportedPlugUsage(
				"Listed among plug types in the Lao PDR country information for the 2024 ASEAN Tourism Forum; regulatory status is unspecified.",
				"Ministry of Information, Culture and Tourism of the Lao PDR", laosPowerGuide),
		},
		"LC": worldStandards("G"),
		"LI": worldStandards("CJ"),
		"LK": {
			PlugD: {
				Status:     PlugLegacy,
				Scope:      "Existing 5 A round-pin sockets may be used until worn out or August 2038, whichever is earlier.",
				Authority:  "Public Utilities Commission of Sri Lanka",
				VerifiedOn: reviewDec2026,
				Source:     sriLankanPlugFAQ,
			},
			PlugG: {
				Status:     PlugMandatory,
				Standard:   "Sri Lanka national standard, 13 A square-pin system",
				Scope:      "Sole national standard for non-industrial plugs and socket outlets. Applies to the transition to Type G installations.",
				Authority:  "Public Utilities Commission of Sri Lanka",
				VerifiedOn: reviewDec2026,
				Source:     sriLankanSockets,
			},
			PlugM: {
				Status:     PlugLegacy,
				Scope:      "Existing wiring for the socket types in use before the change may remain for its useful life, no later than 16 August 2038. The regulator lists the 15 A round-pin design among them.",
				Authority:  "Public Utilities Commission of Sri Lanka",
				VerifiedOn: reviewDec2026,
				Source:     sriLankanSockets,
			},
		},
		"LT": worldStandards("CF"),
		"LU": worldStandards("CF"),
		"LV": worldStandards("CF"),
		"MA": worldStandards("CE"),
		"MD": worldStandards("CF"),
		"ME": worldStandards("CF"),
		"MK": worldStandards("CF"),
		"ML": worldStandards("CE"),
		"MT": worldStandards("G"),
		"MV": {
			PlugC: reportedPlugUsage(
				"Reported as a socket type used in the Maldives in a People’s Majlis summit guide; prevalence and regulatory status are unspecified.",
				"People’s Majlis, Maldives", maldivesMajlisGuide),
			PlugD: worldStandards("D")[PlugD],
			PlugG: {
				Status:     PlugMandatory,
				Standard:   "BS 1363",
				Scope:      "Sockets for loads not exceeding 13 A must be Type G. Any other socket must conform to IEC 60884. Applies to new installations and specified modifications, repairs, upgrades or safety risks.",
				Authority:  "Utility Regulatory Authority, Maldives",
				VerifiedOn: reviewDec2026,
				Source:     maldivesInstallation,
			},
			PlugM: {
				Status:     PlugStandardized,
				Standard:   "BS 546",
				Scope:      "BS 546 sockets for loads up to 15 A, which corresponds to the 15 A Type M design. Any other socket must conform to IEC 60884. Applies to new installations and specified modifications, repairs, upgrades or safety risks.",
				Authority:  "Utility Regulatory Authority, Maldives",
				VerifiedOn: reviewDec2026,
				Source:     maldivesInstallation,
			},
		},
		"MW": worldStandards("G"),
		"MX": worldStandards("AB"),
		"MY": {
			PlugG: {
				Status:     PlugPermitted,
				Standard:   "MS 589-1 / BS 1363-1",
				Scope:      "13 A fused plugs. Other designs are also permitted.",
				Authority:  "Suruhanjaya Tenaga",
				VerifiedOn: reviewDec2026,
				Source:     "https://www.st.gov.my/what-types-plug-tops-are-permitted-use-malaysia",
			},
		},
		"NI": worldStandards("AB"),
		"NL": worldStandards("CF"),
		"NO": worldStandards("CF"),
		"NP": {
			PlugC: reportedPlugUsage(
				"Nepal Tourism Board reports sockets accepting two-round-pin plugs; this family maps to Type C.",
				"Nepal Tourism Board", nepalTourismGuide),
			PlugD: reportedPlugUsage(
				"Illustrated as a commonly used three-round-pin socket and plug in Nepal in FAO participant information.",
				"Food and Agriculture Organization of the United Nations", nepalFAOGuide),
			PlugM: reportedPlugUsage(
				"Illustrated as a commonly used larger three-round-pin socket and plug in Nepal in FAO participant information.",
				"Food and Agriculture Organization of the United Nations", nepalFAOGuide),
		},
		"NR": worldStandards("I"),
		"NU": worldStandards("I"),
		"NZ": {
			PlugI: {
				Status:     PlugStandardized,
				Standard:   "AS/NZS 3112",
				Scope:      "Plugs for typical domestic outlets. Other standards apply in specific settings.",
				Authority:  "WorkSafe New Zealand",
				VerifiedOn: reviewDec2026,
				Source:     "https://www.worksafe.govt.nz/topic-and-industry/electricity/appliances-and-fittings/core-requirements/",
			},
		},
		"PA": worldStandards("AB"),
		"PE": {
			PlugA: reportedPlugUsage(
				"The national statistics institute lists Type A in its country electrical information.",
				"Instituto Nacional de Estadística e Informática", peruPowerGuide),
			PlugB: reportedPlugUsage(
				"The national statistics institute lists Type B in its country electrical information.",
				"Instituto Nacional de Estadística e Informática", peruPowerGuide),
			PlugC: reportedPlugUsage(
				"The national statistics institute lists Type C in its country electrical information.",
				"Instituto Nacional de Estadística e Informática", peruPowerGuide),
			PlugL: reportedPlugUsage(
				"The national statistics institute lists Type L in its country electrical information.",
				"Instituto Nacional de Estadística e Informática", peruPowerGuide),
		},
		"PG": worldStandards("I"),
		"PH": {
			PlugA: reportedPlugUsage(
				"Type A, B and C outlet formats specified for a Philippine Tourism Promotions Board event booth.",
				"Tourism Promotions Board Philippines", philippinesBooth),
			PlugB: reportedPlugUsage(
				"Type A, B and C outlet formats specified for a Philippine Tourism Promotions Board event booth.",
				"Tourism Promotions Board Philippines", philippinesBooth),
			PlugC: reportedPlugUsage(
				"Type A, B and C outlet formats specified for a Philippine Tourism Promotions Board event booth.",
				"Tourism Promotions Board Philippines", philippinesBooth),
		},
		"PL": worldStandards("CE"),
		"PR": worldStandards("AB"),
		"PT": worldStandards("CF"),
		"PW": worldStandards("AB"),
		"RO": worldStandards("CF"),
		"RS": worldStandards("CF"),
		"RU": worldStandards("CF"),
		"RW": {
			PlugC: reportedPlugUsage(
				"Described as the most commonly used plug in Rwanda; regulatory status is unspecified.",
				"World Standards", rwandaWorldStandards),
			PlugE: reportedPlugUsage(
				"Described as the socket system Rwanda adopted historically; regulatory status is unspecified.",
				"World Standards", rwandaWorldStandards),
			PlugF: reportedPlugUsage(
				"Described as rarely found in Rwanda; regulatory status is unspecified.",
				"World Standards", rwandaWorldStandards),
			PlugG: {
				Status:     PlugMandatory,
				Standard:   "RS IEC 60884-1",
				Scope:      "Appliance connections in the 2019 Rwanda Building Code. The code specifies Type G alongside the general product standard.",
				Authority:  "Republic of Rwanda",
				VerifiedOn: reviewDec2026,
				Source:     "https://www.minijust.gov.rw/fileadmin/user_upload/Minijust/Official_gazettes_2/___________2019_Official_Gazettes/____May/Special_of_16.04.2019_Kuzahura_ubucuruzi_Insolvancy___Ibyiciro_inyubako_impushya_kubaka___Imitunganyirize_imijyi_imyubakire.pdf#page=583",
			},
		},
		"SA": worldStandards("G"),
		"SC": worldStandards("G"),
		"SE": worldStandards("CF"),
		"SG": {
			PlugG: {
				Status:     PlugMandatory,
				Standard:   "SS 145-1",
				Scope:      "Safety standard for controlled 13 A rectangular-pin mains plugs offered for sale. Other plug designs have separate rules.",
				Authority:  "Consumer Product Safety Office",
				VerifiedOn: reviewDec2026,
				Source:     "https://www.consumerproductsafety.gov.sg/suppliers/cpsr/list-of-controlled-goods/",
			},
		},
		"SI": worldStandards("CF"),
		"SK": worldStandards("CE"),
		"SM": worldStandards("CFL"),
		"ST": worldStandards("CF"),
		"SV": worldStandards("AB"),
		"TC": worldStandards("AB"),
		"TH": {
			PlugA: reportedPlugUsage(
				"Two-flat-pin plug family compatible with common Thai two-hole sockets.",
				"Tourism Authority of Thailand", thailandPowerGuide),
			PlugB: reportedPlugUsage(
				"The Government of Thailand's 2026 Annual Meetings visitor guide says Type B is supported by hybrid sockets, though becoming less common; it does not state a regulatory status.",
				"Government of Thailand, 2026 Annual Meetings", thailandGovGuide),
			PlugC: reportedPlugUsage(
				"Two-round-pin plug family compatible with common Thai two-hole sockets.",
				"Tourism Authority of Thailand", thailandPowerGuide),
			PlugO: {
				Status:     PlugStandardized,
				Standard:   "TIS 166-2549",
				Scope:      "Thai household plug and socket system, including the 16 A grounded design.",
				Authority:  "Thai Industrial Standards Institute",
				VerifiedOn: reviewDec2026,
				Source:     "https://www.tisi.go.th/data/standard/fulltext_e/tis166_2549.pdf",
			},
		},
		"TL": worldStandards("CEFI"),
		"TN": worldStandards("CE"),
		"TO": worldStandards("I"),
		"TR": worldStandards("CF"),
		"TT": worldStandards("AB"),
		"TV": worldStandards("I"),
		"TW": worldStandards("AB"),
		"UA": worldStandards("CF"),
		"UG": worldStandards("G"),
		"US": {
			PlugA: {
				Status:     PlugStandardized,
				Standard:   "ANSI/NEMA WD 6",
				Scope:      "NEMA 1-15P plug.",
				Authority:  "US Department of Energy",
				Source:     usPlugDimensions,
				VerifiedOn: reviewDec2026,
			},
			PlugB: {
				Status:     PlugStandardized,
				Standard:   "ANSI/NEMA WD 6",
				Scope:      "NEMA 5-15P plug.",
				Authority:  "US Department of Energy",
				Source:     usPlugDimensions,
				VerifiedOn: reviewDec2026,
			},
		},
		"UY": {
			PlugC: reportedPlugUsage(
				"Montevideo municipal tourism guidance lists Type C for Uruguay.",
				"Municipality of Montevideo", uruguayTourismGuide),
			PlugF: reportedPlugUsage(
				"Montevideo municipal tourism guidance lists Type F for Uruguay.",
				"Municipality of Montevideo", uruguayTourismGuide),
			PlugI: reportedPlugUsage(
				"Montevideo municipal tourism guidance lists Type I for Uruguay.",
				"Municipality of Montevideo", uruguayTourismGuide),
			PlugL: reportedPlugUsage(
				"Montevideo municipal tourism guidance lists Type L for Uruguay.",
				"Municipality of Montevideo", uruguayTourismGuide),
		},
		"VE": worldStandards("AB"),
		"VG": worldStandards("AB"),
		"VN": {
			PlugA: reportedPlugUsage(
				"Listed among plug types used in Viet Nam in a UN Tourism guide prepared with the national tourism authority.",
				"UN Tourism and Viet Nam Ministry of Culture, Sports and Tourism", vietnamTourismGuide),
			PlugC: reportedPlugUsage(
				"Listed among plug types used in Viet Nam in a UN Tourism guide prepared with the national tourism authority.",
				"UN Tourism and Viet Nam Ministry of Culture, Sports and Tourism", vietnamTourismGuide),
			PlugF: reportedPlugUsage(
				"Listed among plug types used in Viet Nam in a UN Tourism guide prepared with the national tourism authority.",
				"UN Tourism and Viet Nam Ministry of Culture, Sports and Tourism", vietnamTourismGuide),
		},
		"WS": worldStandards("I"),
		"ZA": {
			PlugM: {
				Status:     PlugPermitted,
				Standard:   "SANS 164-1",
				Scope:      "Large round-pin outlets may accompany the compact design.",
				Authority:  "South African Bureau of Standards",
				Source:     southAfricanSockets,
				VerifiedOn: reviewDec2026,
			},
			PlugN: {
				Status:     PlugMandatory,
				Standard:   "SANS 164-2",
				Scope:      "Under SANS 10142-1, general-purpose socket points in new installations must include a compact outlet. Other designs may accompany it.",
				Authority:  "South African Bureau of Standards",
				Source:     southAfricanSockets,
				VerifiedOn: reviewDec2026,
			},
		},
	}
}}
