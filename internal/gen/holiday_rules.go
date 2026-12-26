package main

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

const (
	reviewedStartYear = 2026
	reviewedEndYear   = 2030
)

type reviewedCountrySpec struct {
	country string
	build   func(year int) []event
}

func swissCantonCodes() []string {
	cantons := make([]string, 0, len(swissCantons))
	for canton := range swissCantons {
		cantons = append(cantons, canton)
	}
	slices.Sort(cantons)
	return cantons
}

var reviewedCountries = []reviewedCountrySpec{
	{"AR", argentina}, {"AT", austria}, {"AU", australiaNational}, {"BE", belgium}, {"BG", bulgaria}, {"CA", canadaFederal}, {"CH", switzerland},
	{"CL", chile}, {"CO", colombia}, {"CY", cyprus}, {"CZ", czechia},
	{"DE", germanyNational}, {"DK", denmark}, {"EE", estonia}, {"FI", finland},
	{"GR", greece}, {"HR", croatia}, {"HU", hungary}, {"IE", ireland},
	{"ID", indonesia}, {"IT", italy}, {"KR", korea}, {"LT", lithuania}, {"LU", luxembourg}, {"LV", latvia},
	{"MT", malta}, {"MX", mexico}, {"NL", netherlands}, {"NO", norway},
	{"NZ", newZealand}, {"PL", poland}, {"PT", portugal}, {"RO", romania},
	{"SE", sweden}, {"SI", slovenia}, {"SK", slovakia}, {"TR", turkey}, {"TW", taiwan}, {"ZA", southAfrica},
}

// These sources are reviewed legislation and annual publications. They are
// separate from the rolling feeds downloaded by fetchCalendars.
var reviewedSources = map[string]calendarSource{
	"AU-NAT":   {"AU", "https://www.fairwork.gov.au/employment-conditions/public-holidays/2026-public-holidays", ""},
	"AU-2027":  {"AU", "https://www.fairwork.gov.au/employment-conditions/public-holidays/2027-public-holidays", "2026-12-18"},
	"AU-ACT":   {"AU", "https://www.cmtedd.act.gov.au/__data/assets/pdf_file/0004/2155495/ACT-Public-Holidays-2026.pdf", ""},
	"AU-NSW":   {"AU", "https://www.nsw.gov.au/about-nsw/public-holidays", ""},
	"AU-NT":    {"AU", "https://nt.gov.au/nt-public-holidays", ""},
	"AU-QLD":   {"AU", "https://www.qld.gov.au/recreation/travel/holidays/public", ""},
	"AU-SA":    {"AU", "https://safework.sa.gov.au/resources/public-holidays", ""},
	"AU-TAS":   {"AU", "https://worksafe.tas.gov.au/topics/laws-and-compliance/public-holidays", ""},
	"AU-VIC":   {"AU", "https://business.vic.gov.au/business-information/public-holidays/victorian-public-holidays-2026", ""},
	"AU-WA":    {"AU", "https://www.wa.gov.au/service/employment/workplace-arrangements/public-holidays-western-australia", "2026-11-05"},
	"TW-ACT":   {"TW", "https://law.moj.gov.tw/LawClass/LawAll.aspx?pcode=D0020095", "2025-05-28"},
	"TW-2026":  {"TW", "https://www.dgpa.gov.tw/information?pid=12685&uid=41", "2025-10-02"},
	"TW-2027":  {"TW", "https://www.dgpa.gov.tw/information?pid=13114&uid=41", "2026-09-30"},
	"ID-8-24":  {"ID", "https://peraturan.bpk.go.id/Details/276688/keppres-no-8-tahun-2024-hari-hari-libur", "2024-01-29"},
	"ID-2026":  {"ID", "https://kemenkopmk.go.id/sites/default/files/pengumuman/2025-09/SKB%20Libur%20Nasional%20dan%20Cuti%20Bersama%20Tahun%202026.pdf", "2025-09-19"},
	"ID-2027":  {"ID", "https://www2.kemenkopmk.go.id/sites/default/files/pengumuman/2026-09/SKB%20Libur%20Nasional%20dan%20Cuti%20Bersama%20Tahun%202027.pdf", "2026-09-15"},
	"AR-1103":  {"AR", "https://www.argentina.gob.ar/normativa/nacional/norma-430580/texto", "2026-09-28"},
	"AR-164":   {"AR", "https://www.boletinoficial.gob.ar/detalleAviso/primera/336753/20251226", "2025-12-26"},
	"AR-27399": {"AR", "https://www.argentina.gob.ar/normativa/nacional/ley-27399-281835", "2017-10-18"},
	"AR-614":   {"AR", "https://www.argentina.gob.ar/normativa/nacional/416911/texto", "2025-08-28"},
	"AR-FER":   {"AR", "https://www.argentina.gob.ar/feriados", ""},
	"PT-234":   {"PT", "https://diariodarepublica.pt/dr/detalhe/lei/8-2016-74007209", "2016-04-01"},
	"DE-2026":  {"DE", "https://www.bundesbank.de/resource/blob/764518/84d26dc9e3e0cc1e6e3042290df060ff/472B63F073F071307366337C94F8C870/feiertage-in-deutschland-1-data.pdf", ""},
	"DE-2027":  {"DE", "https://www.bundesbank.de/resource/blob/764518/3629a4cd43381209f860d4e5a190fede/472B63F073F071307366337C94F8C870/feiertage-in-deutschland-1-data.pdf", ""},
	"DE-BMI":   {"DE", "https://www.bmi.bund.de/DE/themen/verfassung/staatliche-symbole/nationale-feiertage/nationale-feiertage-node.html", ""},
	"KR-ACT":   {"KR", "https://www.law.go.kr/lsInfoP.do?lsiSeq=283311&viewCls=lsRvsDocInfoR", "2026-02-10"},
	"KR-DEC":   {"KR", "https://www.law.go.kr/lsInfoP.do?lsiSeq=285779&viewCls=lsRvsDocInfoR", "2026-04-30"},
	"KR-ELECT": {"KR", "https://www.law.go.kr/lsLawLinkInfo.do?chrClsCd=010202&lsJoLnkSeq=1000236766", ""},
	"KR-KASI":  {"KR", "https://astro.kasi.re.kr/life/post/calendarData", ""},
	"KR-2026":  {"KR", "https://astro.kasi.re.kr/life/post/calendarData?year=2026", ""},
	"KR-2027":  {"KR", "https://astro.kasi.re.kr/life/post/calendarData?year=2027", ""},
	"KR-LAB":   {"KR", "https://www.law.go.kr/LSW/lsInfoP.do?lsiSeq=285439", "2026-04-09"},
	"BR-AC":    {"BR", "https://legis.ac.gov.br/", ""},
	"BR-AL":    {"BR", "https://sapl.al.al.leg.br/", ""},
	"BR-AM":    {"BR", "https://sapl.al.am.leg.br/", ""},
	"BR-AP":    {"BR", "https://al.ap.gov.br/", ""},
	"BR-BA":    {"BR", "https://www.feiradesantana.ba.gov.br/servico.asp?id=20&link=segov%2Fferiados.asp", ""},
	"BR-CE":    {"BR", "https://www.al.ce.gov.br/", ""},
	"BR-DF":    {"BR", "https://www.sinj.df.gov.br/sinj/Norma/48692/Lei_963_12_12_1995.html", "1995-12-12"},
	"BR-ES":    {"BR", "https://www3.al.es.gov.br/Arquivo/Documents/legislacao/html/LEI110102019.html", "2019-07-04"},
	"BR-MA":    {"BR", "https://legislacao.al.ma.leg.br/", ""},
	"BR-MS":    {"BR", "https://aacpdappls.net.ms.gov.br/appls/legislacao/", ""},
	"BR-PA":    {"BR", "https://sapl.alepa.pa.gov.br/", ""},
	"BR-PB":    {"BR", "https://sapl.al.pb.leg.br/", ""},
	"BR-PE":    {"BR", "https://legis.alepe.pe.gov.br/texto.aspx?id=27164", "2017-06-08"},
	"BR-PI":    {"BR", "https://sapl.al.pi.leg.br/", ""},
	"BR-RJ":    {"BR", "https://www.alerj.rj.gov.br/", ""},
	"BR-RN":    {"BR", "https://www.al.rn.leg.br/", ""},
	"BR-RO":    {"BR", "https://sapl.al.ro.leg.br/", ""},
	"BR-RR":    {"BR", "https://al.rr.leg.br/", ""},
	"BR-RS":    {"BR", "https://www.al.rs.gov.br/legis/", ""},
	"BR-SC":    {"BR", "https://leis.alesc.sc.gov.br/html/2004/12906_2004_lei.html", "2004-01-22"},
	"BR-SE":    {"BR", "https://aleselegis.al.se.leg.br/", ""},
	"BR-SP":    {"BR", "https://www.al.sp.gov.br/repositorio/legislacao/lei/1997/compilacao-lei-9497-05.03.1997.html", "1997-03-05"},
	"BR-TO":    {"BR", "https://www.al.to.leg.br/", ""},
	"CA-CLC":   {"CA", "https://laws-lois.justice.gc.ca/eng/acts/L-2/page-22.html", ""},
	"CA-AB":    {"CA", "https://www.alberta.ca/alberta-general-holidays", ""},
	"CA-BC":    {"CA", "https://www2.gov.bc.ca/gov/content/employment-business/employment-standards-advice/employment-standards/statutory-holidays", ""},
	"CA-MB":    {"CA", "https://www.gov.mb.ca/labour/standards/doc,gen-holidays-after-april-30-07,factsheet.html", ""},
	"CA-NB":    {"CA", "https://www2.gnb.ca/content/gnb/en/departments/post-secondary_education_training_and_labour/People/content/EmploymentStandards/PublicHolidays.html", ""},
	"CA-NL":    {"CA", "https://www.gov.nl.ca/ecc/labour/nonunion/paid-public-holidays/", ""},
	"CA-NS":    {"CA", "https://novascotia.ca/lae/employmentrights/holidaychart.asp", ""},
	"CA-NT":    {"CA", "https://www.ece.gov.nt.ca/en/services/employment-standards/statutory-holidays", ""},
	"CA-NU":    {"CA", "https://www.nu-lso.ca/general-holidays", ""},
	"CA-ON":    {"CA", "https://www.ontario.ca/document/your-guide-employment-standards-act-0/public-holidays", ""},
	"CA-PE":    {"CA", "https://www.princeedwardisland.ca/en/information/workforce-advanced-learning-and-population/paid-holidays", ""},
	"CA-QC":    {"CA", "https://www.cnesst.gouv.qc.ca/en/working-conditions/leave/statutory-holidays/list-paid-statutory-holidays", ""},
	"CA-SK":    {"CA", "https://www.saskatchewan.ca/business/employment-standards/public-statutory-holidays/list-of-saskatchewan-public-holidays", ""},
	"CA-YT":    {"CA", "https://yukon.ca/en/find-yukon-statutory-holiday", ""},
	"AT-ARG":   {"AT", "https://www.ris.bka.gv.at/GeltendeFassung.wxe?Abfrage=Bundesnormen&Gesetzesnummer=10008541", ""},
	"BE-WET":   {"BE", "https://www.belgium.be/nl/over_belgie/land/belgie_in_een_notendop/feestdagen", ""},
	"IT-260":   {"IT", "https://www.normattiva.it/uri-res/N2Ls?urn:nir:stato:legge:1949-05-27;260", "1949-05-27"},
	"IT-151":   {"IT", "https://www.normattiva.it/uri-res/N2Ls?urn:nir:stato:legge:2025-10-08;151", "2025-10-10"},
	"MX-LFT":   {"MX", "https://www.diputados.gob.mx/LeyesBiblio/ref/lft.htm", ""},
	"NL-ATW":   {"NL", "https://wetten.overheid.nl/BWBR0002448/", ""},
	"NZ-HA":    {"NZ", "https://www.legislation.govt.nz/act/public/2003/0129/latest/whole.html", ""},
	"NZ-MAT":   {"NZ", "https://www.legislation.govt.nz/act/public/2022/0014/latest/whole.html", "2022-04-12"},
	"CL-BCN":   {"CL", "https://www.bcn.cl/leychile/navegar?idNorma=1098409", ""},
	"CL-21357": {"CL", "https://www.bcn.cl/leychile/navegar?idNorma=1161547", "2021-06-19"},
	"DK-LOV":   {"DK", "https://www.retsinformation.dk/eli/lta/2023/214", "2023-03-06"},
	"FI-FIN":   {"FI", "https://almanakka.helsinki.fi/en/flag-days-and-holidays/flag-days-in-finland/", ""},
	"IE-OWTA":  {"IE", "https://www.irishstatutebook.ie/eli/1997/act/20/enacted/en/html", "1997-05-07"},
	"IE-SI50":  {"IE", "https://www.irishstatutebook.ie/eli/2022/si/50/made/en/html", "2022-02-07"},
	"NO-LOV":   {"NO", "https://lovdata.no/dokument/NL/lov/1995-02-24-12", ""},
	"NO-MAY":   {"NO", "https://lovdata.no/dokument/NL/lov/1947-04-26-1", ""},
	"PL-1951":  {"PL", "https://isap.sejm.gov.pl/isap.nsf/DocDetails.xsp?id=WDU19510040028", ""},
	"PL-2024":  {"PL", "https://isap.sejm.gov.pl/isap.nsf/DocDetails.xsp?id=WDU20240001965", "2024-12-30"},
	"SE-SFS":   {"SE", "https://www.riksdagen.se/sv/dokument-och-lagar/dokument/svensk-forfattningssamling/lag-1989253-om-allmanna-helgdagar_sfs-1989-253/", ""},
	"CO-51":    {"CO", "https://www.funcionpublica.gov.co/eva/gestornormativo/norma.php?i=4106", "1983-12-06"},
	"CO-2578":  {"CO", "https://www.secretariasenado.gov.co/", "2026-06-01"},
	"CZ-245":   {"CZ", "https://www.zakonyprolidi.cz/cs/2000-245", "2000-08-09"},
	"HU-MT":    {"HU", "https://net.jogtar.hu/jogszabaly?docid=a1200001.tv", ""},
	"RO-CM":    {"RO", "https://legislatie.just.ro/", ""},
	"ZA-PHA":   {"ZA", "https://www.gov.za/documents/public-holidays-act", "1994-12-07"},
	"BG-LC":    {"BG", "https://www.government.bg/", ""},
	"EE-PETS":  {"EE", "https://www.riigiteataja.ee/akt/127011998005", "1998-01-27"},
	"GR-4808":  {"GR", "https://www.hli.gov.gr/", "2021-06-19"},
	"HR-110":   {"HR", "https://narodne-novine.nn.hr/clanci/sluzbeni/2019_11_110_2212.html", "2019-11-15"},
	"LT-DK":    {"LT", "https://www.e-tar.lt/portal/lt/legalAct/TAR.52EE1A9C8D46", ""},
	"LU-CT":    {"LU", "https://legilux.public.lu/", ""},
	"LV-SAD":   {"LV", "https://likumi.lv/ta/id/72654-par-svetku-atceres-un-atzimejamam-dienam", ""},
	"SI-ZPDPD": {"SI", "https://www.pisrs.si/Pis.web/pregledPredpisa?id=ZAKO572", ""},
	"SK-241":   {"SK", "https://www.slov-lex.sk/", ""},
	"TR-2429":  {"TR", "https://www.mevzuat.gov.tr/mevzuatmetin/1.5.2429.htm", "1981-03-19"},
	"TR-6752":  {"TR", "https://www.resmigazete.gov.tr/eskiler/2016/10/20161029-3.htm", "2016-10-29"},
	"TR-DIY":   {"TR", "https://vakithesaplama.diyanet.gov.tr/dinigunler.php", ""},

	"CY-2026": {"CY", "https://www.centralbank.cy/images/media/pdf_el/Bank-Holidays-2026-GR.pdf", "2025-08-14"},
	"CY-2027": {"CY", "https://www.centralbank.cy/images/media/pdf_el/Bank_Holidays_2027_Greek.pdf", "2026-04-06"},
	"CY-2028": {"CY", "https://www.centralbank.cy/images/media/pdf_el/Bank-Holidays-2028-Greek.pdf", "2026-04-06"},
	"CY-CBC":  {"CY", "https://www.centralbank.cy/el/the-bank/working-hours-bank-holidays", ""},
	"CH-SECO": {"CH", "https://www.seco.admin.ch/dam/de/sd-web/x5LtHPJdNis5/Anhang-Feiertage-Schweiz-Auszug-ArG-ArGV1-5-SECO-SB-2024-DE.pdf", "2024-12-12"},
	"MT-252":  {"MT", "https://legislation.mt/eli/cap/252/mlt/pdf", ""},

	// Federal statutes for the calculated 2027 Brazilian national holidays.
	"BR-662":   {"BR", "https://www.planalto.gov.br/ccivil_03/leis/l0662.htm", "1949-04-13"},
	"BR-6802":  {"BR", "https://www.planalto.gov.br/ccivil_03/leis/l6802.htm", "1980-07-01"},
	"BR-9093":  {"BR", "https://www.planalto.gov.br/ccivil_03/leis/l9093.htm", "1995-09-13"},
	"BR-14759": {"BR", "https://www.planalto.gov.br/ccivil_03/_ato2023-2026/2023/lei/l14759.htm", "2023-12-22"},
}

// Gregorian Easter Sunday, using the Meeus/Jones/Butcher algorithm.
func easterSunday(year int) time.Time {
	a, b, c := year%19, year/100, year%100
	d, e := b/4, b%4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i, k := c/4, c%4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	n := h + l - 7*m + 114
	return time.Date(year, time.Month(n/31), n%31+1, 0, 0, 0, 0, time.UTC)
}

// rules builds the calculated national holidays of one calendar and year.
type rules struct {
	year   int
	easter time.Time
	source string
}

// on returns a holiday on date, in time.DateOnly form.
func (r rules) on(date, name string) event {
	return event{date: date, kind: "National", source: r.source, name: name, status: "Calculated"}
}

// fixed returns a holiday on the same month and day every year, such as "12-25".
func (r rules) fixed(monthDay, name string) event {
	return r.on(fmt.Sprintf("%d-%s", r.year, monthDay), name)
}

// easterDay returns a holiday offset days after Easter Sunday.
func (r rules) easterDay(offset int, name string) event {
	return r.on(r.easter.AddDate(0, 0, offset).Format(time.DateOnly), name)
}

// mergeRegional combines national holidays with regional extras, keeping the
// national entry if a movable feast ever coincides with a regional date.
func mergeRegional(national, regional []event) []event {
	occupied := make(map[string]bool, len(national))
	out := make([]event, 0, len(national)+len(regional))
	for _, e := range national {
		occupied[e.date] = true
		out = append(out, e)
	}
	for _, e := range regional {
		if !occupied[e.date] {
			occupied[e.date] = true
			out = append(out, e)
		}
	}
	slices.SortFunc(out, func(a, b event) int { return strings.Compare(a.date, b.date) })
	return out
}

func nthWeekday(year int, month time.Month, wd time.Weekday, n int) string {
	first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	offset := (int(wd) - int(first.Weekday()) + 7) % 7
	return first.AddDate(0, 0, offset+(n-1)*7).Format(time.DateOnly)
}

// Orthodox Easter Sunday in the Gregorian calendar (Meeus Julian algorithm + 13 days for 1900–2099).
func orthodoxEasterSunday(year int) time.Time {
	a := year % 4
	b := year % 7
	c := year % 19
	d := (19*c + 15) % 30
	e := (2*a + 4*b - d + 34) % 7
	month := (d + e + 114) / 31
	day := (d+e+114)%31 + 1
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC).AddDate(0, 0, 13)
}

// mergeSameDate keeps one entry per civil date, preserving coinciding names in note,
// and sorts the resulting slice in ascending date order.
func mergeSameDate(raw []event) []event {
	byDate := make(map[string]int, len(raw))
	out := make([]event, 0, len(raw))
	for _, e := range raw {
		if idx, exists := byDate[e.date]; exists {
			if out[idx].note == "" {
				out[idx].note = e.name
			} else {
				out[idx].note += "; " + e.name
			}
			continue
		}
		byDate[e.date] = len(out)
		out = append(out, e)
	}
	slices.SortFunc(out, func(a, b event) int { return strings.Compare(a.date, b.date) })
	return out
}

func reviewedCalendars(brByYear map[int][]event) map[string]map[int][]event {
	areas := map[string]map[int][]event{}
	for _, spec := range reviewedCountries {
		areas[spec.country] = map[int][]event{}
		for year := reviewedStartYear; year <= reviewedEndYear; year++ {
			if events := spec.build(year); events != nil {
				areas[spec.country][year] = events
			}
		}
	}
	for _, land := range germanLaender() {
		areas[land] = map[int][]event{}
	}
	for _, prov := range canadianJurisdictions() {
		areas[prov] = map[int][]event{}
	}
	for _, canton := range swissCantonCodes() {
		areas[canton] = map[int][]event{}
	}
	for _, code := range australianJurisdictions() {
		areas[code] = map[int][]event{}
	}
	for year := reviewedStartYear; year <= reviewedEndYear; year++ {
		natDE := areas["DE"][year]
		for _, land := range germanLaender() {
			areas[land][year] = mergeRegional(natDE, germanyLandExtras(land, year))
		}
		for _, prov := range canadianJurisdictions() {
			areas[prov][year] = canadaProvince(prov, year)
		}
		for _, canton := range swissCantonCodes() {
			areas[canton][year] = swissCanton(canton, year)
		}
		for _, code := range australianJurisdictions() {
			areas[code][year] = australiaJurisdiction(code, year)
		}
	}
	// Federal optional leave does not transfer to state calendars.
	for _, uf := range brazilianUFs() {
		areas[uf] = map[int][]event{}
	}
	for year, brEvents := range brByYear {
		var national []event
		for _, e := range brEvents {
			if e.kind == "National" {
				national = append(national, e)
			}
		}
		for _, uf := range brazilianUFs() {
			areas[uf][year] = mergeRegional(national, brazilStateExtras(uf, year))
		}
	}
	return areas
}
