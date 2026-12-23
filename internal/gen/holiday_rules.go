package main

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// These sources are reviewed legislation and annual publications. They are
// separate from the rolling feeds downloaded by fetchCalendars.
var reviewedSources = map[string]calendarSource{
	"PT-234":   {"PT", "https://diariodarepublica.pt/dr/detalhe/lei/8-2016-74007209", "2016-04-01"},
	"DE-2026":  {"DE", "https://www.bundesbank.de/resource/blob/764518/84d26dc9e3e0cc1e6e3042290df060ff/472B63F073F071307366337C94F8C870/feiertage-in-deutschland-1-data.pdf", ""},
	"DE-2027":  {"DE", "https://www.bundesbank.de/resource/blob/764518/3629a4cd43381209f860d4e5a190fede/472B63F073F071307366337C94F8C870/feiertage-in-deutschland-1-data.pdf", ""},
	"DE-BMI":   {"DE", "https://www.bmi.bund.de/DE/themen/verfassung/staatliche-symbole/nationale-feiertage/nationale-feiertage-node.html", ""},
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

func portugal(year int) []event {
	easter := easterSunday(year)
	fixed := func(md, name string) event {
		return event{date: fmt.Sprintf("%d-%s", year, md), kind: "National", source: "PT-234", name: name, status: "Calculated"}
	}
	movable := func(offset int, name string) event { return fixed(easter.AddDate(0, 0, offset).Format("01-02"), name) }
	return []event{
		fixed("01-01", "Ano Novo"), movable(-2, "Sexta-feira Santa"), movable(0, "Domingo de Páscoa"),
		fixed("04-25", "Dia da Liberdade"), fixed("05-01", "Dia do Trabalhador"), movable(60, "Corpo de Deus"),
		fixed("06-10", "Dia de Portugal"), fixed("08-15", "Assunção de Nossa Senhora"),
		fixed("10-05", "Implantação da República"), fixed("11-01", "Dia de Todos os Santos"),
		fixed("12-01", "Restauração da Independência"), fixed("12-08", "Imaculada Conceição"), fixed("12-25", "Natal"),
	}
}

// Wednesday strictly before November 23 (falling on Nov 16–22).
func bussUndBettag(year int) string {
	nov22 := time.Date(year, time.November, 22, 0, 0, 0, 0, time.UTC)
	offset := (int(nov22.Weekday()) - int(time.Wednesday) + 7) % 7
	return nov22.AddDate(0, 0, -offset).Format(time.DateOnly)
}

func germanyNational(year int) []event {
	easter := easterSunday(year)
	source, status := "DE-BMI", "Calculated"
	if year == 2026 || year == 2027 {
		source, status = fmt.Sprintf("DE-%d", year), "Confirmed"
	}
	makeEvent := func(md, name string) event {
		return event{date: fmt.Sprintf("%d-%s", year, md), name: name, source: source, kind: "National", status: status}
	}
	movable := func(offset int, name string) event {
		return makeEvent(easter.AddDate(0, 0, offset).Format("01-02"), name)
	}
	return []event{
		makeEvent("01-01", "Neujahr"),
		movable(-2, "Karfreitag"),
		movable(1, "Ostermontag"),
		makeEvent("05-01", "Tag der Arbeit"),
		movable(39, "Christi Himmelfahrt"),
		movable(50, "Pfingstmontag"),
		makeEvent("10-03", "Tag der Deutschen Einheit"),
		makeEvent("12-25", "Erster Weihnachtstag"),
		makeEvent("12-26", "Zweiter Weihnachtstag"),
	}
}

// Statewide statutory holidays per Land Feiertagsgesetz. Municipality-only
// observances (such as Mariä Himmelfahrt in parts of Bavaria or Fronleichnam
// in parts of Saxony and Thuringia) are excluded from statewide calendars.
func germanyLandExtras(land string, year int) []event {
	easter := easterSunday(year)
	fixed := func(md, name string) event {
		return event{date: fmt.Sprintf("%d-%s", year, md), name: name, source: "DE-BMI", kind: "Regional", status: "Calculated"}
	}
	movable := func(offset int, name string) event {
		return fixed(easter.AddDate(0, 0, offset).Format("01-02"), name)
	}
	var out []event
	switch land {
	case "DE-BB":
		out = append(out, movable(0, "Ostersonntag"), movable(49, "Pfingstsonntag"), fixed("10-31", "Reformationstag"))
	case "DE-BE":
		out = append(out, fixed("03-08", "Internationaler Frauentag"))
		if year == 2028 {
			out = append(out, fixed("06-17", "75. Jahrestag des Volksaufstandes in der DDR"))
		}
	case "DE-BW", "DE-BY":
		out = append(out, fixed("01-06", "Heilige Drei Könige"), movable(60, "Fronleichnam"), fixed("11-01", "Allerheiligen"))
	case "DE-HB", "DE-HH", "DE-NI", "DE-SH":
		out = append(out, fixed("10-31", "Reformationstag"))
	case "DE-HE":
		out = append(out, movable(60, "Fronleichnam"))
	case "DE-MV":
		out = append(out, fixed("03-08", "Internationaler Frauentag"), fixed("10-31", "Reformationstag"))
	case "DE-NW", "DE-RP":
		out = append(out, movable(60, "Fronleichnam"), fixed("11-01", "Allerheiligen"))
	case "DE-SL":
		out = append(out, movable(60, "Fronleichnam"), fixed("08-15", "Mariä Himmelfahrt"), fixed("11-01", "Allerheiligen"))
	case "DE-SN":
		out = append(out, fixed("10-31", "Reformationstag"), event{date: bussUndBettag(year), name: "Buß- und Bettag", source: "DE-BMI", kind: "Regional", status: "Calculated"})
	case "DE-ST":
		out = append(out, fixed("01-06", "Heilige Drei Könige"), fixed("10-31", "Reformationstag"))
	case "DE-TH":
		out = append(out, fixed("09-20", "Weltkindertag"), fixed("10-31", "Reformationstag"))
	}
	return out
}

var germanLaender = []string{
	"DE-BB", "DE-BE", "DE-BW", "DE-BY", "DE-HB", "DE-HE", "DE-HH", "DE-MV",
	"DE-NI", "DE-NW", "DE-RP", "DE-SH", "DE-SL", "DE-SN", "DE-ST", "DE-TH",
}

var brazilianUFs = []string{
	"BR-AC", "BR-AL", "BR-AM", "BR-AP", "BR-BA", "BR-CE", "BR-DF", "BR-ES", "BR-GO",
	"BR-MA", "BR-MG", "BR-MS", "BR-MT", "BR-PA", "BR-PB", "BR-PE", "BR-PI", "BR-PR",
	"BR-RJ", "BR-RN", "BR-RO", "BR-RR", "BR-RS", "BR-SC", "BR-SE", "BR-SP", "BR-TO",
}

// Santa Catarina Lei nº 10.306/1996 (as amended by Leis nº 12.906/2004 and
// nº 13.408/2005) transfers Aug 11 and Nov 25 to the following Sunday when
// they fall on a weekday (Monday–Friday).
func santaCatarinaSunday(year int, month time.Month, day int, name string) event {
	d := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	observed := false
	if wd := d.Weekday(); wd >= time.Monday && wd <= time.Friday {
		d = d.AddDate(0, 0, int(7-wd))
		observed = true
	}
	return event{date: d.Format(time.DateOnly), name: name, source: "BR-SC", kind: "Regional", observed: observed, status: "Calculated"}
}

// Statewide statutory holidays per Brazilian federative unit (Federal Law
// 9.093/1995 and state legislation). Municipal holidays and federal/state
// executive optional leave (ponto facultativo) are excluded.
func brazilStateExtras(uf string, year int) []event {
	easter := easterSunday(year)
	fixed := func(md, name string) event {
		return event{date: fmt.Sprintf("%d-%s", year, md), name: name, source: uf, kind: "Regional", status: "Calculated"}
	}
	movable := func(offset int, name string) event {
		return fixed(easter.AddDate(0, 0, offset).Format("01-02"), name)
	}
	switch uf {
	case "BR-AC":
		return []event{
			fixed("01-20", "Dia do Católico"),
			fixed("01-23", "Dia do Evangélico"),
			fixed("03-08", "Dia Internacional da Mulher"),
			fixed("06-15", "Aniversário do Estado do Acre"),
			fixed("09-05", "Dia da Amazônia"),
			fixed("11-17", "Assinatura do Tratado de Petrópolis"),
		}
	case "BR-AL":
		return []event{
			fixed("06-24", "São João"),
			fixed("06-29", "São Pedro"),
			fixed("09-16", "Emancipação Política de Alagoas"),
		}
	case "BR-AM":
		return []event{
			fixed("09-05", "Elevação do Amazonas à Categoria de Província"),
			fixed("12-08", "Nossa Senhora da Conceição"),
		}
	case "BR-AP":
		return []event{
			fixed("03-19", "Dia de São José"),
			fixed("05-15", "Dia de Cabralzinho"),
			fixed("07-25", "Dia de São Tiago"),
			fixed("09-13", "Criação do Território Federal do Amapá"),
		}
	case "BR-BA":
		return []event{fixed("07-02", "Independência da Bahia")}
	case "BR-CE":
		return []event{
			fixed("03-19", "Dia de São José"),
			fixed("03-25", "Data Magna do Ceará"),
		}
	case "BR-DF":
		return []event{fixed("11-30", "Dia do Evangélico")}
	case "BR-ES":
		return []event{movable(8, "Nossa Senhora da Penha")}
	case "BR-MA":
		return []event{fixed("07-28", "Adesão do Maranhão à Independência do Brasil")}
	case "BR-MS":
		return []event{fixed("10-11", "Criação do Estado de Mato Grosso do Sul")}
	case "BR-PA":
		return []event{fixed("08-15", "Adesão do Grão-Pará à Independência do Brasil")}
	case "BR-PB":
		return []event{fixed("08-05", "Fundação do Estado da Paraíba")}
	case "BR-PE":
		return []event{fixed("03-06", "Data Magna de Pernambuco")}
	case "BR-PI":
		return []event{fixed("10-19", "Dia do Piauí")}
	case "BR-RJ":
		return []event{
			movable(-47, "Terça-feira de Carnaval"),
			fixed("04-23", "Dia de São Jorge"),
			movable(60, "Corpus Christi"),
		}
	case "BR-RN":
		return []event{fixed("10-03", "Mártires de Cunhaú e Uruaçu")}
	case "BR-RO":
		return []event{fixed("01-04", "Criação do Estado de Rondônia")}
	case "BR-RR":
		return []event{fixed("10-05", "Criação do Estado de Roraima")}
	case "BR-RS":
		return []event{fixed("09-20", "Revolução Farroupilha")}
	case "BR-SC":
		return []event{
			santaCatarinaSunday(year, time.August, 11, "Data Magna de Santa Catarina"),
			santaCatarinaSunday(year, time.November, 25, "Dia de Santa Catarina de Alexandria"),
		}
	case "BR-SE":
		return []event{fixed("07-08", "Emancipação Política de Sergipe")}
	case "BR-SP":
		return []event{fixed("07-09", "Revolução Constitucionalista")}
	case "BR-TO":
		return []event{
			fixed("08-15", "Dia do Senhor do Bonfim"),
			fixed("09-08", "Nossa Senhora da Natividade"),
			fixed("10-05", "Criação do Estado do Tocantins"),
		}
	default:
		// BR-GO, BR-MG, BR-MT, BR-PR have no separate general statewide statutory
		// holidays beyond the federal national calendar.
		return nil
	}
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

// Federal national holidays under Lei 662/1949 (as amended by Lei 10.607/2002),
// Lei 6.802/1980 and Lei 14.759/2023. Good Friday is not in those laws: Lei
// 9.093/1995 Art. 2 allows municipalities to declare it a religious holiday.
// It is included because the MGI federal calendar lists it as national.
// Optional days (ponto facultativo, Carnival, Corpus Christi, etc.) are
// excluded. Used only until the MGI ordinance for the year is published.
func brazilNational(year int) []event {
	easter := easterSunday(year)
	ev := func(date, name, source string) event {
		return event{date: date, name: name, source: source, kind: "National", status: "Calculated"}
	}
	return []event{
		ev(fmt.Sprintf("%d-01-01", year), "Confraternização Universal", "BR-662"),
		ev(easter.AddDate(0, 0, -2).Format(time.DateOnly), "Paixão de Cristo", "BR-9093"),
		ev(fmt.Sprintf("%d-04-21", year), "Tiradentes", "BR-662"),
		ev(fmt.Sprintf("%d-05-01", year), "Dia Mundial do Trabalho", "BR-662"),
		ev(fmt.Sprintf("%d-09-07", year), "Independência do Brasil", "BR-662"),
		ev(fmt.Sprintf("%d-10-12", year), "Nossa Senhora Aparecida", "BR-6802"),
		ev(fmt.Sprintf("%d-11-02", year), "Finados", "BR-662"),
		ev(fmt.Sprintf("%d-11-15", year), "Proclamação da República", "BR-662"),
		ev(fmt.Sprintf("%d-11-20", year), "Dia Nacional de Zumbi e da Consciência Negra", "BR-14759"),
		ev(fmt.Sprintf("%d-12-25", year), "Natal", "BR-662"),
	}
}

var canadianJurisdictions = []string{
	"CA-AB", "CA-BC", "CA-MB", "CA-NB", "CA-NL", "CA-NS", "CA-NT",
	"CA-NU", "CA-ON", "CA-PE", "CA-QC", "CA-SK", "CA-YT",
}

func nthWeekday(year int, month time.Month, wd time.Weekday, n int) string {
	first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	offset := (int(wd) - int(first.Weekday()) + 7) % 7
	return first.AddDate(0, 0, offset+(n-1)*7).Format(time.DateOnly)
}

// Victoria Day / National Patriots' Day: Monday strictly preceding May 25.
func victoriaDay(year int) string {
	may24 := time.Date(year, time.May, 24, 0, 0, 0, 0, time.UTC)
	offset := (int(may24.Weekday()) - int(time.Monday) + 7) % 7
	return may24.AddDate(0, 0, -offset).Format(time.DateOnly)
}

// Under the Holidays Act (R.S.C., 1985, c. H-5, s. 2(2)), when July 1 falls on
// a Sunday, July 2 is the statutory Canada Day holiday across Canada.
func canadaDayDate(year int) (string, bool) {
	jul1 := time.Date(year, time.July, 1, 0, 0, 0, 0, time.UTC)
	if jul1.Weekday() == time.Sunday {
		return fmt.Sprintf("%d-07-02", year), true
	}
	return fmt.Sprintf("%d-07-01", year), false
}

// Federal general holidays under the Canada Labour Code (Part III, Division V).
func canadaFederal(year int) []event {
	easter := easterSunday(year)
	julDate, julObs := canadaDayDate(year)
	ev := func(date, name string, observed bool) event {
		return event{date: date, name: name, source: "CA-CLC", kind: "National", observed: observed, status: "Calculated"}
	}
	return []event{
		ev(fmt.Sprintf("%d-01-01", year), "New Year's Day", false),
		ev(easter.AddDate(0, 0, -2).Format(time.DateOnly), "Good Friday", false),
		ev(victoriaDay(year), "Victoria Day", false),
		ev(julDate, "Canada Day", julObs),
		ev(nthWeekday(year, time.September, time.Monday, 1), "Labour Day", false),
		ev(fmt.Sprintf("%d-09-30", year), "National Day for Truth and Reconciliation", false),
		ev(nthWeekday(year, time.October, time.Monday, 2), "Thanksgiving Day", false),
		ev(fmt.Sprintf("%d-11-11", year), "Remembrance Day", false),
		ev(fmt.Sprintf("%d-12-25", year), "Christmas Day", false),
		ev(fmt.Sprintf("%d-12-26", year), "Boxing Day", false),
	}
}

// Provincial and territorial statutory general holidays under each
// jurisdiction's employment/labour standards legislation. Public-service-only
// and optional civic days are excluded.
func canadaProvince(code string, year int) []event {
	easter := easterSunday(year)
	goodFriday := easter.AddDate(0, 0, -2).Format(time.DateOnly)
	easterMonday := easter.AddDate(0, 0, 1).Format(time.DateOnly)
	feb3Mon := nthWeekday(year, time.February, time.Monday, 3)
	victoria := victoriaDay(year)
	julDate, julObs := canadaDayDate(year)
	aug1Mon := nthWeekday(year, time.August, time.Monday, 1)
	aug3Mon := nthWeekday(year, time.August, time.Monday, 3)
	labour := nthWeekday(year, time.September, time.Monday, 1)
	thanksgiving := nthWeekday(year, time.October, time.Monday, 2)

	nat := func(date, name string, observed bool) event {
		return event{date: date, name: name, source: code, kind: "National", observed: observed, status: "Calculated"}
	}
	reg := func(date, name string) event {
		return event{date: date, name: name, source: code, kind: "Regional", status: "Calculated"}
	}
	jan1 := fmt.Sprintf("%d-01-01", year)
	jun21 := fmt.Sprintf("%d-06-21", year)
	jun24 := fmt.Sprintf("%d-06-24", year)
	jul9 := fmt.Sprintf("%d-07-09", year)
	sep30 := fmt.Sprintf("%d-09-30", year)
	nov11 := fmt.Sprintf("%d-11-11", year)
	dec25 := fmt.Sprintf("%d-12-25", year)
	dec26 := fmt.Sprintf("%d-12-26", year)

	switch code {
	case "CA-AB":
		return []event{
			nat(jan1, "New Year's Day", false),
			reg(feb3Mon, "Alberta Family Day"),
			nat(goodFriday, "Good Friday", false),
			nat(victoria, "Victoria Day", false),
			nat(julDate, "Canada Day", julObs),
			nat(labour, "Labour Day", false),
			nat(thanksgiving, "Thanksgiving Day", false),
			nat(nov11, "Remembrance Day", false),
			nat(dec25, "Christmas Day", false),
		}
	case "CA-BC":
		return []event{
			nat(jan1, "New Year's Day", false),
			reg(feb3Mon, "Family Day"),
			nat(goodFriday, "Good Friday", false),
			nat(victoria, "Victoria Day", false),
			nat(julDate, "Canada Day", julObs),
			reg(aug1Mon, "British Columbia Day"),
			nat(labour, "Labour Day", false),
			nat(sep30, "National Day for Truth and Reconciliation", false),
			nat(thanksgiving, "Thanksgiving Day", false),
			nat(nov11, "Remembrance Day", false),
			nat(dec25, "Christmas Day", false),
		}
	case "CA-MB":
		return []event{
			nat(jan1, "New Year's Day", false),
			reg(feb3Mon, "Louis Riel Day"),
			nat(goodFriday, "Good Friday", false),
			nat(victoria, "Victoria Day", false),
			nat(julDate, "Canada Day", julObs),
			nat(labour, "Labour Day", false),
			nat(sep30, "National Day for Truth and Reconciliation", false),
			nat(thanksgiving, "Thanksgiving Day", false),
			nat(dec25, "Christmas Day", false),
		}
	case "CA-NB":
		return []event{
			nat(jan1, "New Year's Day", false),
			reg(feb3Mon, "Family Day"),
			nat(goodFriday, "Good Friday", false),
			nat(julDate, "Canada Day", julObs),
			reg(aug1Mon, "New Brunswick Day"),
			nat(labour, "Labour Day", false),
			nat(nov11, "Remembrance Day", false),
			nat(dec25, "Christmas Day", false),
		}
	case "CA-NL":
		return []event{
			nat(jan1, "New Year's Day", false),
			nat(goodFriday, "Good Friday", false),
			nat(julDate, "Memorial Day", julObs),
			nat(labour, "Labour Day", false),
			nat(nov11, "Remembrance Day", false),
			nat(dec25, "Christmas Day", false),
		}
	case "CA-NS":
		return []event{
			nat(jan1, "New Year's Day", false),
			reg(feb3Mon, "Nova Scotia Heritage Day"),
			nat(goodFriday, "Good Friday", false),
			nat(julDate, "Canada Day", julObs),
			nat(labour, "Labour Day", false),
			nat(dec25, "Christmas Day", false),
		}
	case "CA-NT":
		return []event{
			nat(jan1, "New Year's Day", false),
			nat(goodFriday, "Good Friday", false),
			nat(victoria, "Victoria Day", false),
			reg(jun21, "National Indigenous Peoples Day"),
			nat(julDate, "Canada Day", julObs),
			reg(aug1Mon, "Civic Holiday"),
			nat(labour, "Labour Day", false),
			nat(sep30, "National Day for Truth and Reconciliation", false),
			nat(thanksgiving, "Thanksgiving Day", false),
			nat(nov11, "Remembrance Day", false),
			nat(dec25, "Christmas Day", false),
		}
	case "CA-NU":
		return []event{
			nat(jan1, "New Year's Day", false),
			nat(goodFriday, "Good Friday", false),
			nat(victoria, "Victoria Day", false),
			nat(julDate, "Canada Day", julObs),
			reg(jul9, "Nunavut Day"),
			reg(aug1Mon, "Civic Holiday"),
			nat(labour, "Labour Day", false),
			nat(sep30, "National Day for Truth and Reconciliation", false),
			nat(thanksgiving, "Thanksgiving Day", false),
			nat(nov11, "Remembrance Day", false),
			nat(dec25, "Christmas Day", false),
		}
	case "CA-ON":
		return []event{
			nat(jan1, "New Year's Day", false),
			reg(feb3Mon, "Family Day"),
			nat(goodFriday, "Good Friday", false),
			nat(victoria, "Victoria Day", false),
			nat(julDate, "Canada Day", julObs),
			nat(labour, "Labour Day", false),
			nat(thanksgiving, "Thanksgiving Day", false),
			nat(dec25, "Christmas Day", false),
			nat(dec26, "Boxing Day", false),
		}
	case "CA-PE":
		return []event{
			nat(jan1, "New Year's Day", false),
			reg(feb3Mon, "Islander Day"),
			nat(goodFriday, "Good Friday", false),
			nat(julDate, "Canada Day", julObs),
			nat(labour, "Labour Day", false),
			nat(sep30, "National Day for Truth and Reconciliation", false),
			nat(nov11, "Remembrance Day", false),
			nat(dec25, "Christmas Day", false),
		}
	case "CA-QC":
		const qcEasterNote = "Vendredi saint ou lundi de Pâques, au choix de l'employeur"
		gf := nat(goodFriday, "Vendredi saint", false)
		gf.note = qcEasterNote
		return []event{
			nat(jan1, "Jour de l'An", false),
			gf,
			{date: easterMonday, name: "Lundi de Pâques", source: code, kind: "Optional", note: qcEasterNote, status: "Calculated"},
			reg(victoria, "Journée nationale des patriotes"),
			reg(jun24, "Fête nationale du Québec"),
			nat(julDate, "Fête du Canada", julObs),
			nat(labour, "Fête du Travail", false),
			nat(thanksgiving, "Action de grâces", false),
			nat(dec25, "Jour de Noël", false),
		}
	case "CA-SK":
		return []event{
			nat(jan1, "New Year's Day", false),
			reg(feb3Mon, "Family Day"),
			nat(goodFriday, "Good Friday", false),
			nat(victoria, "Victoria Day", false),
			nat(julDate, "Canada Day", julObs),
			reg(aug1Mon, "Saskatchewan Day"),
			nat(labour, "Labour Day", false),
			nat(thanksgiving, "Thanksgiving Day", false),
			nat(nov11, "Remembrance Day", false),
			nat(dec25, "Christmas Day", false),
		}
	case "CA-YT":
		return []event{
			nat(jan1, "New Year's Day", false),
			nat(goodFriday, "Good Friday", false),
			nat(victoria, "Victoria Day", false),
			reg(jun21, "National Indigenous Peoples Day"),
			nat(julDate, "Canada Day", julObs),
			reg(aug3Mon, "Discovery Day"),
			nat(labour, "Labour Day", false),
			nat(sep30, "National Day for Truth and Reconciliation", false),
			nat(thanksgiving, "Thanksgiving Day", false),
			nat(nov11, "Remembrance Day", false),
			nat(dec25, "Christmas Day", false),
		}
	default:
		return nil
	}
}

// Austria nationwide statutory holidays under Arbeitsruhegesetz § 7 Abs. 2.
func austria(year int) []event {
	easter := easterSunday(year)
	fixed := func(md, name string) event {
		return event{date: fmt.Sprintf("%d-%s", year, md), kind: "National", source: "AT-ARG", name: name, status: "Calculated"}
	}
	movable := func(offset int, name string) event {
		return fixed(easter.AddDate(0, 0, offset).Format("01-02"), name)
	}
	return []event{
		fixed("01-01", "Neujahr"),
		fixed("01-06", "Heilige Drei Könige"),
		movable(1, "Ostermontag"),
		fixed("05-01", "Staatsfeiertag"),
		movable(39, "Christi Himmelfahrt"),
		movable(50, "Pfingstmontag"),
		movable(60, "Fronleichnam"),
		fixed("08-15", "Mariä Himmelfahrt"),
		fixed("10-26", "Nationalfeiertag"),
		fixed("11-01", "Allerheiligen"),
		fixed("12-08", "Mariä Empfängnis"),
		fixed("12-25", "Christtag"),
		fixed("12-26", "Stefanitag"),
	}
}

// Belgium nationwide statutory holidays (10 wettelijke feestdagen).
func belgium(year int) []event {
	easter := easterSunday(year)
	fixed := func(md, name string) event {
		return event{date: fmt.Sprintf("%d-%s", year, md), kind: "National", source: "BE-WET", name: name, status: "Calculated"}
	}
	movable := func(offset int, name string) event {
		return fixed(easter.AddDate(0, 0, offset).Format("01-02"), name)
	}
	return []event{
		fixed("01-01", "Nieuwjaar"),
		movable(1, "Paasmaandag"),
		fixed("05-01", "Feest van de Arbeid"),
		movable(39, "Onze-Lieve-Heer-Hemelvaart"),
		movable(50, "Pinkstermaandag"),
		fixed("07-21", "Nationale feestdag"),
		fixed("08-15", "Onze-Lieve-Vrouw-Hemelvaart"),
		fixed("11-01", "Allerheiligen"),
		fixed("11-11", "Wapenstilstand"),
		fixed("12-25", "Kerstmis"),
	}
}

// Italy nationwide statutory holidays under Law 260/1949 and Law 151/2025
// (which reinstated October 4, San Francesco d'Assisi, effective 2026).
func italy(year int) []event {
	easter := easterSunday(year)
	fixed := func(md, name, src string) event {
		return event{date: fmt.Sprintf("%d-%s", year, md), kind: "National", source: src, name: name, status: "Calculated"}
	}
	movable := func(offset int, name string) event {
		return fixed(easter.AddDate(0, 0, offset).Format("01-02"), name, "IT-260")
	}
	return []event{
		fixed("01-01", "Capodanno", "IT-260"),
		fixed("01-06", "Epifania", "IT-260"),
		movable(0, "Pasqua"),
		movable(1, "Lunedì dell'Angelo"),
		fixed("04-25", "Festa della Liberazione", "IT-260"),
		fixed("05-01", "Festa del Lavoro", "IT-260"),
		fixed("06-02", "Festa della Repubblica", "IT-260"),
		fixed("08-15", "Assunzione di Maria", "IT-260"),
		fixed("10-04", "San Francesco d'Assisi", "IT-151"),
		fixed("11-01", "Ognissanti", "IT-260"),
		fixed("12-08", "Immacolata Concezione", "IT-260"),
		fixed("12-25", "Natale", "IT-260"),
		fixed("12-26", "Santo Stefano", "IT-260"),
	}
}

// Mexico statutory holidays under Ley Federal del Trabajo Art. 74, including
// sexennial October 1 presidential inauguration years (2024, 2030, ...).
func mexico(year int) []event {
	ev := func(date, name string, observed bool) event {
		return event{date: date, kind: "National", source: "MX-LFT", name: name, observed: observed, status: "Calculated"}
	}
	feb1Mon := nthWeekday(year, time.February, time.Monday, 1)
	mar3Mon := nthWeekday(year, time.March, time.Monday, 3)
	nov3Mon := nthWeekday(year, time.November, time.Monday, 3)
	out := []event{
		ev(fmt.Sprintf("%d-01-01", year), "Año Nuevo", false),
		ev(feb1Mon, "Día de la Constitución Mexicana", feb1Mon != fmt.Sprintf("%d-02-05", year)),
		ev(mar3Mon, "Natalicio de Benito Juárez", mar3Mon != fmt.Sprintf("%d-03-21", year)),
		ev(fmt.Sprintf("%d-05-01", year), "Día del Trabajo", false),
		ev(fmt.Sprintf("%d-09-16", year), "Día de la Independencia", false),
	}
	if (year-2024)%6 == 0 {
		out = append(out, ev(fmt.Sprintf("%d-10-01", year), "Transmisión del Poder Ejecutivo Federal", false))
	}
	out = append(out,
		ev(nov3Mon, "Día de la Revolución Mexicana", nov3Mon != fmt.Sprintf("%d-11-20", year)),
		ev(fmt.Sprintf("%d-12-25", year), "Navidad", false),
	)
	return out
}

// Netherlands public holidays under Algemene termijnenwet Art. 3. Goede Vrijdag
// and non-lustrum Bevrijdingsdag years are marked Optional because they are not
// general statutory days off across all collective agreements.
func netherlands(year int) []event {
	easter := easterSunday(year)
	ev := func(date, name, kind, note string, observed bool) event {
		return event{date: date, kind: kind, source: "NL-ATW", name: name, note: note, observed: observed, status: "Calculated"}
	}
	movable := func(offset int, name, kind, note string) event {
		return ev(easter.AddDate(0, 0, offset).Format(time.DateOnly), name, kind, note, false)
	}
	kings := time.Date(year, time.April, 27, 0, 0, 0, 0, time.UTC)
	kingsObs := false
	if kings.Weekday() == time.Sunday {
		kings = kings.AddDate(0, 0, -1)
		kingsObs = true
	}
	libKind, libNote := "Optional", "Algemene vrije dag in lustrumjaren (elke 5 jaar)"
	if year%5 == 0 {
		libKind, libNote = "National", ""
	}
	return []event{
		ev(fmt.Sprintf("%d-01-01", year), "Nieuwjaarsdag", "National", "", false),
		movable(-2, "Goede Vrijdag", "Optional", "Gelijk gesteld in Algemene termijnenwet; niet algemeen vrij"),
		movable(0, "Eerste Paasdag", "National", ""),
		movable(1, "Tweede Paasdag", "National", ""),
		ev(kings.Format(time.DateOnly), "Koningsdag", "National", "", kingsObs),
		ev(fmt.Sprintf("%d-05-05", year), "Bevrijdingsdag", libKind, libNote, false),
		movable(39, "Hemelvaartsdag", "National", ""),
		movable(49, "Eerste Pinksterdag", "National", ""),
		movable(50, "Tweede Pinksterdag", "National", ""),
		ev(fmt.Sprintf("%d-12-25", year), "Eerste Kerstdag", "National", "", false),
		ev(fmt.Sprintf("%d-12-26", year), "Tweede Kerstdag", "National", "", false),
	}
}

// New Zealand statutory Mondayisation (Holidays Act 2003 ss. 45 & 45A) for a
// Monday–Friday schedule.
func nzMondayise(year int, month time.Month, day int) (string, bool) {
	d := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	switch d.Weekday() {
	case time.Saturday:
		return d.AddDate(0, 0, 2).Format(time.DateOnly), true
	case time.Sunday:
		return d.AddDate(0, 0, 1).Format(time.DateOnly), true
	default:
		return d.Format(time.DateOnly), false
	}
}

// New Zealand paired Mondayisation/Tuesdayisation for Jan 1–2 and Dec 25–26.
func nzMondayisePair(year int, month time.Month, day1 int) (d1 string, obs1 bool, d2 string, obs2 bool) {
	first := time.Date(year, month, day1, 0, 0, 0, 0, time.UTC)
	second := first.AddDate(0, 0, 1)
	switch first.Weekday() {
	case time.Friday:
		// First is Friday (stays), second is Saturday (shifts to Monday).
		return first.Format(time.DateOnly), false, second.AddDate(0, 0, 2).Format(time.DateOnly), true
	case time.Saturday:
		// First is Saturday (shifts to Monday), second is Sunday (shifts to Tuesday).
		return first.AddDate(0, 0, 2).Format(time.DateOnly), true, second.AddDate(0, 0, 2).Format(time.DateOnly), true
	case time.Sunday:
		// First is Sunday (shifts to Monday), second is Monday (shifts to Tuesday).
		return first.AddDate(0, 0, 1).Format(time.DateOnly), true, second.AddDate(0, 0, 1).Format(time.DateOnly), true
	default:
		return first.Format(time.DateOnly), false, second.Format(time.DateOnly), false
	}
}

// Official Matariki public holiday dates under Te Kāhui o Matariki Public Holiday Act 2022.
var nzMatarikiDates = map[int]string{
	2026: "2026-07-10",
	2027: "2027-06-25",
	2028: "2028-07-14",
	2029: "2029-07-06",
	2030: "2030-06-21",
}

// New Zealand national public holidays (Holidays Act 2003 + Matariki Act 2022)
// for a Monday–Friday schedule (Mondayised/Tuesdayised weekend dates).
func newZealand(year int) []event {
	easter := easterSunday(year)
	ev := func(date, name, src, status string, observed bool) event {
		return event{date: date, kind: "National", source: src, name: name, observed: observed, status: status}
	}
	ny1, ny1Obs, ny2, ny2Obs := nzMondayisePair(year, time.January, 1)
	waitangi, waitangiObs := nzMondayise(year, time.February, 6)
	anzac, anzacObs := nzMondayise(year, time.April, 25)
	xmas, xmasObs, box, boxObs := nzMondayisePair(year, time.December, 25)
	out := []event{
		ev(ny1, "New Year's Day", "NZ-HA", "Calculated", ny1Obs),
		ev(ny2, "Day after New Year's Day", "NZ-HA", "Calculated", ny2Obs),
		ev(waitangi, "Waitangi Day", "NZ-HA", "Calculated", waitangiObs),
		ev(easter.AddDate(0, 0, -2).Format(time.DateOnly), "Good Friday", "NZ-HA", "Calculated", false),
		ev(easter.AddDate(0, 0, 1).Format(time.DateOnly), "Easter Monday", "NZ-HA", "Calculated", false),
		ev(anzac, "Anzac Day", "NZ-HA", "Calculated", anzacObs),
		ev(nthWeekday(year, time.June, time.Monday, 1), "King's Birthday", "NZ-HA", "Calculated", false),
	}
	if mat, ok := nzMatarikiDates[year]; ok {
		out = append(out, ev(mat, "Matariki", "NZ-MAT", "Confirmed", false))
	}
	out = append(out,
		ev(nthWeekday(year, time.October, time.Monday, 4), "Labour Day", "NZ-HA", "Calculated", false),
		ev(xmas, "Christmas Day", "NZ-HA", "Calculated", xmasObs),
		ev(box, "Boxing Day", "NZ-HA", "Calculated", boxObs),
	)
	return out
}

// Chile statutory solstice dates for Día Nacional de los Pueblos Indígenas
// (Ley 21.357, Southern Hemisphere winter solstice in CLT UTC-4).
var clIndigenousDates = map[int]string{
	2026: "2026-06-21",
	2027: "2027-06-21",
	2028: "2028-06-20",
	2029: "2029-06-20",
	2030: "2030-06-21",
}

// Ley 19.668 Monday-shifting rule for June 29 and October 12.
func clMondayShift(year int, month time.Month, day int) (string, bool) {
	d := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	switch d.Weekday() {
	case time.Tuesday:
		return d.AddDate(0, 0, -1).Format(time.DateOnly), true
	case time.Wednesday:
		return d.AddDate(0, 0, -2).Format(time.DateOnly), true
	case time.Thursday:
		return d.AddDate(0, 0, -3).Format(time.DateOnly), true
	case time.Friday:
		return d.AddDate(0, 0, 3).Format(time.DateOnly), true
	default:
		return d.Format(time.DateOnly), false
	}
}

// Ley 20.299 Friday-shifting rule for October 31.
func clOct31Shift(year int) (string, bool) {
	d := time.Date(year, time.October, 31, 0, 0, 0, 0, time.UTC)
	switch d.Weekday() {
	case time.Tuesday:
		return d.AddDate(0, 0, -4).Format(time.DateOnly), true
	case time.Wednesday:
		return d.AddDate(0, 0, 2).Format(time.DateOnly), true
	default:
		return d.Format(time.DateOnly), false
	}
}

func chile(year int) []event {
	easter := easterSunday(year)
	ev := func(date, name, src string, observed bool) event {
		return event{date: date, kind: "National", source: src, name: name, observed: observed, status: "Calculated"}
	}
	out := []event{
		ev(fmt.Sprintf("%d-01-01", year), "Año Nuevo", "CL-BCN", false),
	}
	// Ley 20.983: Jan 2 is a holiday when Jan 1 falls on Sunday.
	if time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC).Weekday() == time.Sunday {
		out = append(out, ev(fmt.Sprintf("%d-01-02", year), "Feriado adicional Año Nuevo", "CL-BCN", true))
	}
	sp, spObs := clMondayShift(year, time.June, 29)
	col, colObs := clMondayShift(year, time.October, 12)
	oct31, oct31Obs := clOct31Shift(year)
	out = append(out,
		ev(easter.AddDate(0, 0, -2).Format(time.DateOnly), "Viernes Santo", "CL-BCN", false),
		ev(easter.AddDate(0, 0, -1).Format(time.DateOnly), "Sábado Santo", "CL-BCN", false),
		ev(fmt.Sprintf("%d-05-01", year), "Día Nacional del Trabajo", "CL-BCN", false),
		ev(fmt.Sprintf("%d-05-21", year), "Día de las Glorias Navales", "CL-BCN", false),
	)
	if ind, ok := clIndigenousDates[year]; ok {
		out = append(out, ev(ind, "Día Nacional de los Pueblos Indígenas", "CL-21357", false))
	}
	out = append(out,
		ev(sp, "San Pedro y San Pablo", "CL-BCN", spObs),
		ev(fmt.Sprintf("%d-07-16", year), "Día de la Virgen del Carmen", "CL-BCN", false),
		ev(fmt.Sprintf("%d-08-15", year), "Asunción de la Virgen", "CL-BCN", false),
	)
	// Ley 20.983: Sep 17 is a holiday when Sep 18 and 19 fall on Saturday and Sunday.
	if time.Date(year, time.September, 18, 0, 0, 0, 0, time.UTC).Weekday() == time.Saturday {
		out = append(out, ev(fmt.Sprintf("%d-09-17", year), "Feriado adicional Fiestas Patrias", "CL-BCN", true))
	}
	out = append(out,
		ev(fmt.Sprintf("%d-09-18", year), "Independencia Nacional", "CL-BCN", false),
		ev(fmt.Sprintf("%d-09-19", year), "Día de las Glorias del Ejército", "CL-BCN", false),
		ev(col, "Encuentro de Dos Mundos", "CL-BCN", colObs),
		ev(oct31, "Día Nacional de las Iglesias Evangélicas y Protestantes", "CL-BCN", oct31Obs),
		ev(fmt.Sprintf("%d-11-01", year), "Todos los Santos", "CL-BCN", false),
		ev(fmt.Sprintf("%d-12-08", year), "Inmaculada Concepción", "CL-BCN", false),
		ev(fmt.Sprintf("%d-12-25", year), "Navidad", "CL-BCN", false),
	)
	return out
}

// First Saturday falling on or after the given month/day.
func saturdayFrom(year int, month time.Month, day int) string {
	d := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	offset := (int(time.Saturday) - int(d.Weekday()) + 7) % 7
	return d.AddDate(0, 0, offset).Format(time.DateOnly)
}

func lastWeekday(year int, month time.Month, wd time.Weekday) string {
	d := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC)
	offset := (int(d.Weekday()) - int(wd) + 7) % 7
	return d.AddDate(0, 0, -offset).Format(time.DateOnly)
}

func denmark(year int) []event {
	easter := easterSunday(year)
	ev := func(date, name string) event {
		return event{date: date, kind: "National", source: "DK-LOV", name: name, status: "Calculated"}
	}
	mov := func(offset int, name string) event {
		return ev(easter.AddDate(0, 0, offset).Format(time.DateOnly), name)
	}
	return []event{
		ev(fmt.Sprintf("%d-01-01", year), "Nytårsdag"),
		mov(-3, "Skærtorsdag"),
		mov(-2, "Langfredag"),
		mov(0, "Påskedag"),
		mov(1, "Anden påskedag"),
		mov(39, "Kristi himmelfartsdag"),
		mov(49, "Pinsedag"),
		mov(50, "Anden pinsedag"),
		ev(fmt.Sprintf("%d-12-25", year), "Juledag"),
		ev(fmt.Sprintf("%d-12-26", year), "Anden juledag"),
	}
}

func finland(year int) []event {
	easter := easterSunday(year)
	ev := func(date, name string) event {
		return event{date: date, kind: "National", source: "FI-FIN", name: name, status: "Calculated"}
	}
	mov := func(offset int, name string) event {
		return ev(easter.AddDate(0, 0, offset).Format(time.DateOnly), name)
	}
	return []event{
		ev(fmt.Sprintf("%d-01-01", year), "Uudenvuodenpäivä"),
		ev(fmt.Sprintf("%d-01-06", year), "Loppiainen"),
		mov(-2, "Pitkäperjantai"),
		mov(0, "Pääsiäispäivä"),
		mov(1, "2. pääsiäispäivä"),
		ev(fmt.Sprintf("%d-05-01", year), "Vappu"),
		mov(39, "Helatorstai"),
		mov(49, "Helluntaipäivä"),
		ev(saturdayFrom(year, time.June, 20), "Juhannuspäivä"),
		ev(saturdayFrom(year, time.October, 31), "Pyhäinpäivä"),
		ev(fmt.Sprintf("%d-12-06", year), "Itsenäisyyspäivä"),
		ev(fmt.Sprintf("%d-12-25", year), "Joulupäivä"),
		ev(fmt.Sprintf("%d-12-26", year), "Tapaninpäivä"),
	}
}

func ireland(year int) []event {
	easter := easterSunday(year)
	ev := func(date, name, src string) event {
		return event{date: date, kind: "National", source: src, name: name, status: "Calculated"}
	}
	// S.I. No. 50/2022: St. Brigid's Day is the first Monday in February,
	// unless February 1 falls on a Friday (in which case Feb 1 itself).
	stBrigid := nthWeekday(year, time.February, time.Monday, 1)
	if time.Date(year, time.February, 1, 0, 0, 0, 0, time.UTC).Weekday() == time.Friday {
		stBrigid = fmt.Sprintf("%d-02-01", year)
	}
	return []event{
		ev(fmt.Sprintf("%d-01-01", year), "New Year's Day", "IE-OWTA"),
		ev(stBrigid, "St. Brigid's Day", "IE-SI50"),
		ev(fmt.Sprintf("%d-03-17", year), "St. Patrick's Day", "IE-OWTA"),
		ev(easter.AddDate(0, 0, 1).Format(time.DateOnly), "Easter Monday", "IE-OWTA"),
		ev(nthWeekday(year, time.May, time.Monday, 1), "May Day", "IE-OWTA"),
		ev(nthWeekday(year, time.June, time.Monday, 1), "June Bank Holiday", "IE-OWTA"),
		ev(nthWeekday(year, time.August, time.Monday, 1), "August Bank Holiday", "IE-OWTA"),
		ev(lastWeekday(year, time.October, time.Monday), "October Bank Holiday", "IE-OWTA"),
		ev(fmt.Sprintf("%d-12-25", year), "Christmas Day", "IE-OWTA"),
		ev(fmt.Sprintf("%d-12-26", year), "St. Stephen's Day", "IE-OWTA"),
	}
}

func norway(year int) []event {
	easter := easterSunday(year)
	ev := func(date, name, src string) event {
		return event{date: date, kind: "National", source: src, name: name, status: "Calculated"}
	}
	mov := func(offset int, name string) event {
		return ev(easter.AddDate(0, 0, offset).Format(time.DateOnly), name, "NO-LOV")
	}
	may17 := fmt.Sprintf("%d-05-17", year)
	whitMonday := mov(50, "Andre pinsedag")
	constitution := ev(may17, "Grunnlovsdagen", "NO-MAY")
	out := []event{
		ev(fmt.Sprintf("%d-01-01", year), "Første nyttårsdag", "NO-LOV"),
		mov(-3, "Skjærtorsdag"),
		mov(-2, "Langfredag"),
		mov(0, "Første påskedag"),
		mov(1, "Andre påskedag"),
		ev(fmt.Sprintf("%d-05-01", year), "Arbeidernes dag", "NO-MAY"),
	}
	if whitMonday.date == may17 {
		constitution.note = whitMonday.name
		out = append(out, constitution)
	} else {
		out = append(out, constitution, whitMonday)
	}
	out = append(out,
		mov(39, "Kristi himmelfartsdag"),
		mov(49, "Første pinsedag"),
		ev(fmt.Sprintf("%d-12-25", year), "Første juledag", "NO-LOV"),
		ev(fmt.Sprintf("%d-12-26", year), "Andre juledag", "NO-LOV"),
	)
	return out
}

func poland(year int) []event {
	easter := easterSunday(year)
	ev := func(date, name, src string) event {
		return event{date: date, kind: "National", source: src, name: name, status: "Calculated"}
	}
	mov := func(offset int, name string) event {
		return ev(easter.AddDate(0, 0, offset).Format(time.DateOnly), name, "PL-1951")
	}
	return []event{
		ev(fmt.Sprintf("%d-01-01", year), "Nowy Rok", "PL-1951"),
		ev(fmt.Sprintf("%d-01-06", year), "Święto Trzech Króli", "PL-1951"),
		mov(0, "Wielkanoc"),
		mov(1, "Poniedziałek Wielkanocny"),
		ev(fmt.Sprintf("%d-05-01", year), "Święto Państwowe", "PL-1951"),
		ev(fmt.Sprintf("%d-05-03", year), "Święto Narodowe Trzeciego Maja", "PL-1951"),
		mov(49, "Zielone Świątki"),
		mov(60, "Boże Ciało"),
		ev(fmt.Sprintf("%d-08-15", year), "Wniebowzięcie Najświętszej Maryi Panny", "PL-1951"),
		ev(fmt.Sprintf("%d-11-01", year), "Wszystkich Świętych", "PL-1951"),
		ev(fmt.Sprintf("%d-11-11", year), "Narodowe Święto Niepodległości", "PL-1951"),
		ev(fmt.Sprintf("%d-12-24", year), "Wigilia Bożego Narodzenia", "PL-2024"),
		ev(fmt.Sprintf("%d-12-25", year), "Pierwszy dzień Bożego Narodzenia", "PL-1951"),
		ev(fmt.Sprintf("%d-12-26", year), "Drugi dzień Bożego Narodzenia", "PL-1951"),
	}
}

func sweden(year int) []event {
	easter := easterSunday(year)
	ev := func(date, name string) event {
		return event{date: date, kind: "National", source: "SE-SFS", name: name, status: "Calculated"}
	}
	mov := func(offset int, name string) event {
		return ev(easter.AddDate(0, 0, offset).Format(time.DateOnly), name)
	}
	return []event{
		ev(fmt.Sprintf("%d-01-01", year), "Nyårsdagen"),
		ev(fmt.Sprintf("%d-01-06", year), "Trettondedag jul"),
		mov(-2, "Långfredagen"),
		mov(0, "Påskdagen"),
		mov(1, "Annandag påsk"),
		ev(fmt.Sprintf("%d-05-01", year), "Första maj"),
		mov(39, "Kristi himmelfärdsdag"),
		mov(49, "Pingstdagen"),
		ev(fmt.Sprintf("%d-06-06", year), "Sveriges nationaldag"),
		ev(saturdayFrom(year, time.June, 20), "Midsommardagen"),
		ev(saturdayFrom(year, time.October, 31), "Alla helgons dag"),
		ev(fmt.Sprintf("%d-12-25", year), "Juldagen"),
		ev(fmt.Sprintf("%d-12-26", year), "Annandag jul"),
	}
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

// Shift d to the following Monday if it is not already a Monday (Ley 51 de 1983).
func emilianiShift(d time.Time) (string, bool) {
	offset := (int(time.Monday) - int(d.Weekday()) + 7) % 7
	return d.AddDate(0, 0, offset).Format(time.DateOnly), offset != 0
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

// Colombia statutory holidays under Ley 51 de 1983 (Ley Emiliani) and
// Ley 2578 de 2026 Art. 6 (adding July 9 Chiquinquirá, effective 2026-06-01).
// When two shifted feasts fall on the same Monday (e.g. July 1, 2030), both
// names are preserved on the single entry via Note.
func colombia(year int) []event {
	easter := easterSunday(year)
	fixed := func(month time.Month, day int, name string) event {
		return event{
			date:   time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Format(time.DateOnly),
			kind:   "National",
			source: "CO-51",
			name:   name,
			status: "Calculated",
		}
	}
	mov := func(d time.Time, name, src string) event {
		shifted, obs := emilianiShift(d)
		return event{
			date:     shifted,
			kind:     "National",
			source:   src,
			name:     name,
			observed: obs,
			status:   "Calculated",
		}
	}
	return mergeSameDate([]event{
		fixed(time.January, 1, "Año Nuevo"),
		mov(time.Date(year, time.January, 6, 0, 0, 0, 0, time.UTC), "Día de los Reyes Magos", "CO-51"),
		mov(time.Date(year, time.March, 19, 0, 0, 0, 0, time.UTC), "Día de San José", "CO-51"),
		{date: easter.AddDate(0, 0, -3).Format(time.DateOnly), kind: "National", source: "CO-51", name: "Jueves Santo", status: "Calculated"},
		{date: easter.AddDate(0, 0, -2).Format(time.DateOnly), kind: "National", source: "CO-51", name: "Viernes Santo", status: "Calculated"},
		fixed(time.May, 1, "Día del Trabajo"),
		mov(easter.AddDate(0, 0, 39), "Ascensión del Señor", "CO-51"),
		mov(easter.AddDate(0, 0, 60), "Corpus Christi", "CO-51"),
		mov(easter.AddDate(0, 0, 68), "Sagrado Corazón de Jesús", "CO-51"),
		mov(time.Date(year, time.June, 29, 0, 0, 0, 0, time.UTC), "San Pedro y San Pablo", "CO-51"),
		mov(time.Date(year, time.July, 9, 0, 0, 0, 0, time.UTC), "Día de Nuestra Señora del Rosario de Chiquinquirá", "CO-2578"),
		fixed(time.July, 20, "Día de la Independencia"),
		fixed(time.August, 7, "Batalla de Boyacá"),
		mov(time.Date(year, time.August, 15, 0, 0, 0, 0, time.UTC), "Asunción de la Virgen", "CO-51"),
		mov(time.Date(year, time.October, 12, 0, 0, 0, 0, time.UTC), "Día de la Raza", "CO-51"),
		mov(time.Date(year, time.November, 1, 0, 0, 0, 0, time.UTC), "Todos los Santos", "CO-51"),
		mov(time.Date(year, time.November, 11, 0, 0, 0, 0, time.UTC), "Independencia de Cartagena", "CO-51"),
		fixed(time.December, 8, "Inmaculada Concepción"),
		fixed(time.December, 25, "Navidad"),
	})
}

// Czech Republic statutory holidays under Act No. 245/2000 Coll. (13 days, no weekend substitution).
func czechia(year int) []event {
	easter := easterSunday(year)
	ev := func(date, name string) event {
		return event{date: date, kind: "National", source: "CZ-245", name: name, status: "Calculated"}
	}
	return []event{
		ev(fmt.Sprintf("%d-01-01", year), "Den obnovy samostatného českého státu"),
		ev(easter.AddDate(0, 0, -2).Format(time.DateOnly), "Velký pátek"),
		ev(easter.AddDate(0, 0, 1).Format(time.DateOnly), "Velikonoční pondělí"),
		ev(fmt.Sprintf("%d-05-01", year), "Svátek práce"),
		ev(fmt.Sprintf("%d-05-08", year), "Den vítězství"),
		ev(fmt.Sprintf("%d-07-05", year), "Den slovanských věrozvěstů Cyrila a Metoděje"),
		ev(fmt.Sprintf("%d-07-06", year), "Den upálení mistra Jana Husa"),
		ev(fmt.Sprintf("%d-09-28", year), "Den české státnosti"),
		ev(fmt.Sprintf("%d-10-28", year), "Den vzniku samostatného československého státu"),
		ev(fmt.Sprintf("%d-11-17", year), "Den boje za svobodu a demokracii"),
		ev(fmt.Sprintf("%d-12-24", year), "Štědrý den"),
		ev(fmt.Sprintf("%d-12-25", year), "1. svátek vánoční"),
		ev(fmt.Sprintf("%d-12-26", year), "2. svátek vánoční"),
	}
}

// Hungary statutory public holidays under Act I of 2012 § 102(1), including
// December 24 (Szenteste) added permanently by Act LXXII of 2026 (effective 2026-11-14).
func hungary(year int) []event {
	easter := easterSunday(year)
	ev := func(date, name string) event {
		return event{date: date, kind: "National", source: "HU-MT", name: name, status: "Calculated"}
	}
	return []event{
		ev(fmt.Sprintf("%d-01-01", year), "Újév"),
		ev(fmt.Sprintf("%d-03-15", year), "Nemzeti ünnep"),
		ev(easter.AddDate(0, 0, -2).Format(time.DateOnly), "Nagypéntek"),
		ev(easter.AddDate(0, 0, 1).Format(time.DateOnly), "Húsvéthétfő"),
		ev(fmt.Sprintf("%d-05-01", year), "A munka ünnepe"),
		ev(easter.AddDate(0, 0, 50).Format(time.DateOnly), "Pünkösdhétfő"),
		ev(fmt.Sprintf("%d-08-20", year), "Az államalapítás ünnepe"),
		ev(fmt.Sprintf("%d-10-23", year), "Az 1956-os forradalom ünnepe"),
		ev(fmt.Sprintf("%d-11-01", year), "Mindenszentek"),
		ev(fmt.Sprintf("%d-12-24", year), "Szenteste"),
		ev(fmt.Sprintf("%d-12-25", year), "Karácsony"),
		ev(fmt.Sprintf("%d-12-26", year), "Karácsony másnapja"),
	}
}

// Romania statutory public holidays under Labour Code (Law 53/2003) Art. 139.
// When Orthodox Easter/Pentecost coincides with a fixed holiday (e.g. June 1 in 2026),
// both names are preserved on the single civil-date entry via Note.
func romania(year int) []event {
	easter := orthodoxEasterSunday(year)
	raw := []event{
		{date: fmt.Sprintf("%d-01-01", year), kind: "National", source: "RO-CM", name: "Anul Nou", status: "Calculated"},
		{date: fmt.Sprintf("%d-01-02", year), kind: "National", source: "RO-CM", name: "A doua zi de Anul Nou", status: "Calculated"},
		{date: fmt.Sprintf("%d-01-06", year), kind: "National", source: "RO-CM", name: "Boboteaza", status: "Calculated"},
		{date: fmt.Sprintf("%d-01-07", year), kind: "National", source: "RO-CM", name: "Sfântul Ioan Botezătorul", status: "Calculated"},
		{date: fmt.Sprintf("%d-01-24", year), kind: "National", source: "RO-CM", name: "Ziua Unirii Principatelor Române", status: "Calculated"},
		{date: easter.AddDate(0, 0, -2).Format(time.DateOnly), kind: "National", source: "RO-CM", name: "Vinerea Mare", status: "Calculated"},
		{date: easter.Format(time.DateOnly), kind: "National", source: "RO-CM", name: "Paștele", status: "Calculated"},
		{date: easter.AddDate(0, 0, 1).Format(time.DateOnly), kind: "National", source: "RO-CM", name: "A doua zi de Paște", status: "Calculated"},
		{date: fmt.Sprintf("%d-05-01", year), kind: "National", source: "RO-CM", name: "Ziua Muncii", status: "Calculated"},
		{date: easter.AddDate(0, 0, 49).Format(time.DateOnly), kind: "National", source: "RO-CM", name: "Rusaliile", status: "Calculated"},
		{date: easter.AddDate(0, 0, 50).Format(time.DateOnly), kind: "National", source: "RO-CM", name: "A doua zi de Rusalii", status: "Calculated"},
		{date: fmt.Sprintf("%d-06-01", year), kind: "National", source: "RO-CM", name: "Ziua Copilului", status: "Calculated"},
		{date: fmt.Sprintf("%d-08-15", year), kind: "National", source: "RO-CM", name: "Adormirea Maicii Domnului", status: "Calculated"},
		{date: fmt.Sprintf("%d-11-30", year), kind: "National", source: "RO-CM", name: "Sfântul Andrei", status: "Calculated"},
		{date: fmt.Sprintf("%d-12-01", year), kind: "National", source: "RO-CM", name: "Ziua Națională", status: "Calculated"},
		{date: fmt.Sprintf("%d-12-25", year), kind: "National", source: "RO-CM", name: "Crăciunul", status: "Calculated"},
		{date: fmt.Sprintf("%d-12-26", year), kind: "National", source: "RO-CM", name: "A doua zi de Crăciun", status: "Calculated"},
	}
	return mergeSameDate(raw)
}

// South Africa statutory public holidays under Public Holidays Act 36 of 1994.
// Under s 2(1), when a public holiday falls on a Sunday, the following Monday is
// also a statutory public holiday (marked Observed: true). Presidential declarations
// under s 2A (when Dec 25 falls on Sunday, as in 2022) do not occur in 2026–2030.
func southAfrica(year int) []event {
	easter := easterSunday(year)
	base := []struct {
		d    time.Time
		name string
	}{
		{time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC), "New Year's Day"},
		{time.Date(year, time.March, 21, 0, 0, 0, 0, time.UTC), "Human Rights Day"},
		{easter.AddDate(0, 0, -2), "Good Friday"},
		{easter.AddDate(0, 0, 1), "Family Day"},
		{time.Date(year, time.April, 27, 0, 0, 0, 0, time.UTC), "Freedom Day"},
		{time.Date(year, time.May, 1, 0, 0, 0, 0, time.UTC), "Workers' Day"},
		{time.Date(year, time.June, 16, 0, 0, 0, 0, time.UTC), "Youth Day"},
		{time.Date(year, time.August, 9, 0, 0, 0, 0, time.UTC), "National Women's Day"},
		{time.Date(year, time.September, 24, 0, 0, 0, 0, time.UTC), "Heritage Day"},
		{time.Date(year, time.December, 16, 0, 0, 0, 0, time.UTC), "Day of Reconciliation"},
		{time.Date(year, time.December, 25, 0, 0, 0, 0, time.UTC), "Christmas Day"},
		{time.Date(year, time.December, 26, 0, 0, 0, 0, time.UTC), "Day of Goodwill"},
	}
	seen := make(map[string]bool, len(base))
	out := make([]event, 0, len(base)+3)
	for _, b := range base {
		ds := b.d.Format(time.DateOnly)
		seen[ds] = true
		out = append(out, event{date: ds, kind: "National", source: "ZA-PHA", name: b.name, status: "Calculated"})
	}
	for _, b := range base {
		if b.d.Weekday() == time.Sunday {
			next := b.d.AddDate(0, 0, 1).Format(time.DateOnly)
			if !seen[next] {
				seen[next] = true
				out = append(out, event{date: next, kind: "National", source: "ZA-PHA", name: b.name, observed: true, status: "Calculated"})
			}
		}
	}
	slices.SortFunc(out, func(a, b event) int { return strings.Compare(a.date, b.date) })
	return out
}

// Bulgaria statutory public holidays under Labour Code Art. 154.
// Under Art. 154(2), when a non-Easter public holiday falls on Saturday or Sunday,
// the next free working day(s) become substitute holidays (Observed: true).
// Nov 1 (Day of the National Awakeners) applies only to educational institutions.
func bulgaria(year int) []event {
	easter := orthodoxEasterSunday(year)
	fixed := []struct {
		d    time.Time
		name string
	}{
		{time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC), "Нова година"},
		{time.Date(year, time.March, 3, 0, 0, 0, 0, time.UTC), "Ден на Освобождението на България от османско иго"},
		{time.Date(year, time.May, 1, 0, 0, 0, 0, time.UTC), "Ден на труда"},
		{time.Date(year, time.May, 6, 0, 0, 0, 0, time.UTC), "Гергьовден"},
		{time.Date(year, time.May, 24, 0, 0, 0, 0, time.UTC), "Ден на светите братя Кирил и Методий"},
		{time.Date(year, time.September, 6, 0, 0, 0, 0, time.UTC), "Ден на Съединението"},
		{time.Date(year, time.September, 22, 0, 0, 0, 0, time.UTC), "Ден на Независимостта на България"},
		{time.Date(year, time.December, 24, 0, 0, 0, 0, time.UTC), "Бъдни вечер"},
		{time.Date(year, time.December, 25, 0, 0, 0, 0, time.UTC), "Рождество Христово"},
		{time.Date(year, time.December, 26, 0, 0, 0, 0, time.UTC), "Рождество Христово (втори ден)"},
	}
	raw := []event{
		{date: easter.AddDate(0, 0, -2).Format(time.DateOnly), kind: "National", source: "BG-LC", name: "Велики петък", status: "Calculated"},
		{date: easter.AddDate(0, 0, -1).Format(time.DateOnly), kind: "National", source: "BG-LC", name: "Велика събота", status: "Calculated"},
		{date: easter.Format(time.DateOnly), kind: "National", source: "BG-LC", name: "Великден", status: "Calculated"},
		{date: easter.AddDate(0, 0, 1).Format(time.DateOnly), kind: "National", source: "BG-LC", name: "Великден (втори ден)", status: "Calculated"},
	}
	occupied := make(map[string]bool, len(fixed)+len(raw)+4)
	for _, e := range raw {
		occupied[e.date] = true
	}
	for _, f := range fixed {
		ds := f.d.Format(time.DateOnly)
		occupied[ds] = true
		raw = append(raw, event{date: ds, kind: "National", source: "BG-LC", name: f.name, status: "Calculated"})
	}
	for _, f := range fixed {
		if f.d.Weekday() != time.Saturday && f.d.Weekday() != time.Sunday {
			continue
		}
		sub := f.d.AddDate(0, 0, 1)
		for sub.Weekday() == time.Saturday || sub.Weekday() == time.Sunday || occupied[sub.Format(time.DateOnly)] {
			sub = sub.AddDate(0, 0, 1)
		}
		ds := sub.Format(time.DateOnly)
		occupied[ds] = true
		raw = append(raw, event{date: ds, kind: "National", source: "BG-LC", name: f.name, observed: true, status: "Calculated"})
	}
	return mergeSameDate(raw)
}

// Estonia statutory public holidays under Pühade ja tähtpäevade seadus (§ 1–2).
func estonia(year int) []event {
	easter := easterSunday(year)
	ev := func(date, name string) event {
		return event{date: date, kind: "National", source: "EE-PETS", name: name, status: "Calculated"}
	}
	return []event{
		ev(fmt.Sprintf("%d-01-01", year), "uusaasta"),
		ev(fmt.Sprintf("%d-02-24", year), "iseseisvuspäev"),
		ev(easter.AddDate(0, 0, -2).Format(time.DateOnly), "suur reede"),
		ev(easter.Format(time.DateOnly), "ülestõusmispühade 1. püha"),
		ev(fmt.Sprintf("%d-05-01", year), "kevadpüha"),
		ev(easter.AddDate(0, 0, 49).Format(time.DateOnly), "nelipühade 1. püha"),
		ev(fmt.Sprintf("%d-06-23", year), "võidupüha"),
		ev(fmt.Sprintf("%d-06-24", year), "jaanipäev"),
		ev(fmt.Sprintf("%d-08-20", year), "taasiseseisvumispäev"),
		ev(fmt.Sprintf("%d-12-24", year), "jõululaupäev"),
		ev(fmt.Sprintf("%d-12-25", year), "esimene jõulupüha"),
		ev(fmt.Sprintf("%d-12-26", year), "teine jõulupüha"),
	}
}

// Greece mandatory statutory public holidays under Law 4808/2021 Art. 60.
// Customary/sector-specific days (Clean Monday, Good Friday, Whit Monday) are excluded.
func greece(year int) []event {
	easter := orthodoxEasterSunday(year)
	ev := func(date, name string) event {
		return event{date: date, kind: "National", source: "GR-4808", name: name, status: "Calculated"}
	}
	return mergeSameDate([]event{
		ev(fmt.Sprintf("%d-01-01", year), "Πρωτοχρονιά"),
		ev(fmt.Sprintf("%d-01-06", year), "Θεοφάνεια"),
		ev(fmt.Sprintf("%d-03-25", year), "25η Μαρτίου"),
		ev(easter.AddDate(0, 0, 1).Format(time.DateOnly), "Δευτέρα του Πάσχα"),
		ev(fmt.Sprintf("%d-05-01", year), "Πρωτομαγιά"),
		ev(fmt.Sprintf("%d-08-15", year), "Κοίμηση της Θεοτόκου"),
		ev(fmt.Sprintf("%d-10-28", year), "28η Οκτωβρίου"),
		ev(fmt.Sprintf("%d-12-25", year), "Χριστούγεννα"),
		ev(fmt.Sprintf("%d-12-26", year), "Επόμενη των Χριστουγέννων"),
	})
}

// Croatia statutory public holidays under Act NN 110/2019 (14 non-working days).
func croatia(year int) []event {
	easter := easterSunday(year)
	ev := func(date, name string) event {
		return event{date: date, kind: "National", source: "HR-110", name: name, status: "Calculated"}
	}
	return mergeSameDate([]event{
		ev(fmt.Sprintf("%d-01-01", year), "Nova godina"),
		ev(fmt.Sprintf("%d-01-06", year), "Bogojavljenje"),
		ev(easter.Format(time.DateOnly), "Uskrs"),
		ev(easter.AddDate(0, 0, 1).Format(time.DateOnly), "Uskrsni ponedjeljak"),
		ev(fmt.Sprintf("%d-05-01", year), "Praznik rada"),
		ev(fmt.Sprintf("%d-05-30", year), "Dan državnosti"),
		ev(easter.AddDate(0, 0, 60).Format(time.DateOnly), "Tijelovo"),
		ev(fmt.Sprintf("%d-06-22", year), "Dan antifašističke borbe"),
		ev(fmt.Sprintf("%d-08-05", year), "Dan pobjede i domovinske zahvalnosti"),
		ev(fmt.Sprintf("%d-08-15", year), "Velika Gospa"),
		ev(fmt.Sprintf("%d-11-01", year), "Svi sveti"),
		ev(fmt.Sprintf("%d-11-18", year), "Dan sjećanja na žrtve Domovinskog rata"),
		ev(fmt.Sprintf("%d-12-25", year), "Božić"),
		ev(fmt.Sprintf("%d-12-26", year), "Sveti Stjepan"),
	})
}

// Lithuania statutory public holidays under Labour Code Art. 123 (16 days).
func lithuania(year int) []event {
	easter := easterSunday(year)
	ev := func(date, name string) event {
		return event{date: date, kind: "National", source: "LT-DK", name: name, status: "Calculated"}
	}
	return mergeSameDate([]event{
		ev(fmt.Sprintf("%d-01-01", year), "Naujųjų metų diena"),
		ev(fmt.Sprintf("%d-02-16", year), "Lietuvos valstybės atkūrimo diena"),
		ev(fmt.Sprintf("%d-03-11", year), "Lietuvos nepriklausomybės atkūrimo diena"),
		ev(easter.Format(time.DateOnly), "Velykų diena"),
		ev(easter.AddDate(0, 0, 1).Format(time.DateOnly), "Antroji Velykų diena"),
		ev(fmt.Sprintf("%d-05-01", year), "Tarptautinė darbo diena"),
		ev(nthWeekday(year, time.May, time.Sunday, 1), "Motinos diena"),
		ev(nthWeekday(year, time.June, time.Sunday, 1), "Tėvo diena"),
		ev(fmt.Sprintf("%d-06-24", year), "Rasos ir Joninių diena"),
		ev(fmt.Sprintf("%d-07-06", year), "Valstybės diena"),
		ev(fmt.Sprintf("%d-08-15", year), "Žolinė"),
		ev(fmt.Sprintf("%d-11-01", year), "Visų Šventųjų diena"),
		ev(fmt.Sprintf("%d-11-02", year), "Mirusiųjų atminimo (Vėlinių) diena"),
		ev(fmt.Sprintf("%d-12-24", year), "Kūčių diena"),
		ev(fmt.Sprintf("%d-12-25", year), "Kalėdų pirmoji diena"),
		ev(fmt.Sprintf("%d-12-26", year), "Kalėdų antroji diena"),
	})
}

// Luxembourg statutory public holidays under Labour Code Art. L.232-2 (11 days).
func luxembourg(year int) []event {
	easter := easterSunday(year)
	ev := func(date, name string) event {
		return event{date: date, kind: "National", source: "LU-CT", name: name, status: "Calculated"}
	}
	return mergeSameDate([]event{
		ev(fmt.Sprintf("%d-01-01", year), "Jour de l'an"),
		ev(easter.AddDate(0, 0, 1).Format(time.DateOnly), "Lundi de Pâques"),
		ev(fmt.Sprintf("%d-05-01", year), "Fête du Travail"),
		ev(fmt.Sprintf("%d-05-09", year), "Journée de l'Europe"),
		ev(easter.AddDate(0, 0, 39).Format(time.DateOnly), "Ascension"),
		ev(easter.AddDate(0, 0, 50).Format(time.DateOnly), "Lundi de Pentecôte"),
		ev(fmt.Sprintf("%d-06-23", year), "Fête nationale"),
		ev(fmt.Sprintf("%d-08-15", year), "Assomption"),
		ev(fmt.Sprintf("%d-11-01", year), "Toussaint"),
		ev(fmt.Sprintf("%d-12-25", year), "Jour de Noël"),
		ev(fmt.Sprintf("%d-12-26", year), "Saint-Étienne"),
	})
}

// Latvia statutory public holidays under "Par svētku, atceres un atzīmējamām dienām".
// If May 4 or November 18 falls on a Saturday or Sunday, the following Monday is
// also a statutory day off (Observed: true).
func latvia(year int) []event {
	easter := easterSunday(year)
	ev := func(date, name string) event {
		return event{date: date, kind: "National", source: "LV-SAD", name: name, status: "Calculated"}
	}
	raw := []event{
		ev(fmt.Sprintf("%d-01-01", year), "Jaungada diena"),
		ev(easter.AddDate(0, 0, -2).Format(time.DateOnly), "Lielā Piektdiena"),
		ev(easter.Format(time.DateOnly), "Pirmās Lieldienas"),
		ev(easter.AddDate(0, 0, 1).Format(time.DateOnly), "Otrās Lieldienas"),
		ev(fmt.Sprintf("%d-05-01", year), "Darba svētki"),
		ev(fmt.Sprintf("%d-05-04", year), "Latvijas Republikas Neatkarības atjaunošanas diena"),
		ev(nthWeekday(year, time.May, time.Sunday, 2), "Mātes diena"),
		ev(easter.AddDate(0, 0, 49).Format(time.DateOnly), "Vasarsvētki"),
		ev(fmt.Sprintf("%d-06-23", year), "Līgo diena"),
		ev(fmt.Sprintf("%d-06-24", year), "Jāņu diena"),
		ev(fmt.Sprintf("%d-11-18", year), "Latvijas Republikas Proklamēšanas diena"),
		ev(fmt.Sprintf("%d-12-24", year), "Ziemassvētku vakars"),
		ev(fmt.Sprintf("%d-12-25", year), "Pirmie Ziemassvētki"),
		ev(fmt.Sprintf("%d-12-26", year), "Otrie Ziemassvētki"),
		ev(fmt.Sprintf("%d-12-31", year), "Vecgada diena"),
	}
	for _, shift := range []struct {
		month time.Month
		day   int
		name  string
	}{
		{time.May, 4, "Latvijas Republikas Neatkarības atjaunošanas diena"},
		{time.November, 18, "Latvijas Republikas Proklamēšanas diena"},
	} {
		d := time.Date(year, shift.month, shift.day, 0, 0, 0, 0, time.UTC)
		if d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
			mon, _ := emilianiShift(d)
			raw = append(raw, event{date: mon, kind: "National", source: "LV-SAD", name: shift.name, observed: true, status: "Calculated"})
		}
	}
	return mergeSameDate(raw)
}

// Slovenia statutory work-free public holidays under ZPDPD (15 days).
func slovenia(year int) []event {
	easter := easterSunday(year)
	ev := func(date, name string) event {
		return event{date: date, kind: "National", source: "SI-ZPDPD", name: name, status: "Calculated"}
	}
	return mergeSameDate([]event{
		ev(fmt.Sprintf("%d-01-01", year), "Novo leto"),
		ev(fmt.Sprintf("%d-01-02", year), "Novo leto (2. dan)"),
		ev(fmt.Sprintf("%d-02-08", year), "Prešernov dan"),
		ev(easter.Format(time.DateOnly), "Velikonočna nedelja"),
		ev(easter.AddDate(0, 0, 1).Format(time.DateOnly), "Velikonočni ponedeljek"),
		ev(fmt.Sprintf("%d-04-27", year), "Dan upora proti okupatorju"),
		ev(fmt.Sprintf("%d-05-01", year), "Praznik dela"),
		ev(fmt.Sprintf("%d-05-02", year), "Praznik dela (2. dan)"),
		ev(easter.AddDate(0, 0, 49).Format(time.DateOnly), "Binkošti"),
		ev(fmt.Sprintf("%d-06-25", year), "Dan državnosti"),
		ev(fmt.Sprintf("%d-08-15", year), "Marijino vnebovzetje"),
		ev(fmt.Sprintf("%d-10-31", year), "Dan reformacije"),
		ev(fmt.Sprintf("%d-11-01", year), "Dan spomina na mrtve"),
		ev(fmt.Sprintf("%d-12-25", year), "Božič"),
		ev(fmt.Sprintf("%d-12-26", year), "Dan samostojnosti in enotnosti"),
	})
}

// Slovakia statutory non-working holidays under Act No. 241/1993 Coll. as amended.
// Sep 1 (Constitution Day) and Nov 17 (Freedom and Democracy Day) are working state
// holidays; May 8 and Sep 15 were temporarily converted to working days for 2026 only.
func slovakia(year int) []event {
	easter := easterSunday(year)
	ev := func(date, name string) event {
		return event{date: date, kind: "National", source: "SK-241", name: name, status: "Calculated"}
	}
	raw := []event{
		ev(fmt.Sprintf("%d-01-01", year), "Deň vzniku Slovenskej republiky"),
		ev(fmt.Sprintf("%d-01-06", year), "Zjavenie Pána"),
		ev(easter.AddDate(0, 0, -2).Format(time.DateOnly), "Veľký piatok"),
		ev(easter.AddDate(0, 0, 1).Format(time.DateOnly), "Veľkonočný pondelok"),
		ev(fmt.Sprintf("%d-05-01", year), "Sviatok práce"),
		ev(fmt.Sprintf("%d-07-05", year), "Sviatok svätého Cyrila a Metoda"),
		ev(fmt.Sprintf("%d-08-29", year), "Výročie SNP"),
		ev(fmt.Sprintf("%d-11-01", year), "Sviatok všetkých svätých"),
		ev(fmt.Sprintf("%d-12-24", year), "Štedrý deň"),
		ev(fmt.Sprintf("%d-12-25", year), "Prvý sviatok vianočný"),
		ev(fmt.Sprintf("%d-12-26", year), "Druhý sviatok vianočný"),
	}
	if year != 2026 {
		raw = append(raw,
			ev(fmt.Sprintf("%d-05-08", year), "Deň víťazstva nad fašizmom"),
			ev(fmt.Sprintf("%d-09-15", year), "Sedembolestná Panna Mária"),
		)
	}
	return mergeSameDate(raw)
}

func reviewedCalendars(brByYear map[int][]event) map[string]map[int][]event {
	areas := map[string]map[int][]event{
		"AT": {}, "BE": {}, "BG": {}, "CA": {}, "CL": {}, "CO": {}, "CZ": {}, "DE": {},
		"DK": {}, "EE": {}, "FI": {}, "GR": {}, "HR": {}, "HU": {}, "IE": {}, "IT": {},
		"LT": {}, "LU": {}, "LV": {}, "MX": {}, "NL": {}, "NO": {}, "NZ": {}, "PL": {},
		"PT": {}, "RO": {}, "SE": {}, "SI": {}, "SK": {}, "ZA": {},
	}
	for _, land := range germanLaender {
		areas[land] = map[int][]event{}
	}
	for _, prov := range canadianJurisdictions {
		areas[prov] = map[int][]event{}
	}
	for year := 2026; year <= 2030; year++ {
		areas["AT"][year] = austria(year)
		areas["BE"][year] = belgium(year)
		areas["BG"][year] = bulgaria(year)
		areas["CL"][year] = chile(year)
		areas["CO"][year] = colombia(year)
		areas["CZ"][year] = czechia(year)
		areas["DK"][year] = denmark(year)
		areas["EE"][year] = estonia(year)
		areas["FI"][year] = finland(year)
		areas["GR"][year] = greece(year)
		areas["HR"][year] = croatia(year)
		areas["HU"][year] = hungary(year)
		areas["IE"][year] = ireland(year)
		areas["IT"][year] = italy(year)
		areas["LT"][year] = lithuania(year)
		areas["LU"][year] = luxembourg(year)
		areas["LV"][year] = latvia(year)
		areas["MX"][year] = mexico(year)
		areas["NL"][year] = netherlands(year)
		areas["NO"][year] = norway(year)
		areas["NZ"][year] = newZealand(year)
		areas["PL"][year] = poland(year)
		areas["PT"][year] = portugal(year)
		areas["RO"][year] = romania(year)
		areas["SE"][year] = sweden(year)
		areas["SI"][year] = slovenia(year)
		areas["SK"][year] = slovakia(year)
		areas["ZA"][year] = southAfrica(year)
		natDE := germanyNational(year)
		areas["DE"][year] = natDE
		for _, land := range germanLaender {
			areas[land][year] = mergeRegional(natDE, germanyLandExtras(land, year))
		}
		areas["CA"][year] = canadaFederal(year)
		for _, prov := range canadianJurisdictions {
			areas[prov][year] = canadaProvince(prov, year)
		}
	}

	// Federal optional leave does not transfer to state calendars.
	for _, uf := range brazilianUFs {
		areas[uf] = map[int][]event{}
	}
	for year, brEvents := range brByYear {
		var national []event
		for _, e := range brEvents {
			if e.kind == "National" {
				national = append(national, e)
			}
		}
		for _, uf := range brazilianUFs {
			areas[uf][year] = mergeRegional(national, brazilStateExtras(uf, year))
		}
	}
	return areas
}
