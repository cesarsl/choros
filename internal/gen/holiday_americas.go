package main

import (
	"fmt"
	"time"
)

func brazilianUFs() []string {
	return []string{
		"BR-AC", "BR-AL", "BR-AM", "BR-AP", "BR-BA", "BR-CE", "BR-DF", "BR-ES", "BR-GO",
		"BR-MA", "BR-MG", "BR-MS", "BR-MT", "BR-PA", "BR-PB", "BR-PE", "BR-PI", "BR-PR",
		"BR-RJ", "BR-RN", "BR-RO", "BR-RR", "BR-RS", "BR-SC", "BR-SE", "BR-SP", "BR-TO",
	}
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

func canadianJurisdictions() []string {
	return []string{"CA-AB", "CA-BC", "CA-MB", "CA-NB", "CA-NL", "CA-NS", "CA-NT", "CA-NU", "CA-ON", "CA-PE", "CA-QC", "CA-SK", "CA-YT"}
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

// Shift d to the following Monday if it is not already a Monday (Ley 51 de 1983).
func emilianiShift(d time.Time) (string, bool) {
	offset := (int(time.Monday) - int(d.Weekday()) + 7) % 7
	return d.AddDate(0, 0, offset).Format(time.DateOnly), offset != 0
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

// Argentina's national holidays under Ley 27.399. Only 2026 contains
// published dates; later years use the statutory weekday transfer rule.
func argentina(year int) []event {
	status := "Calculated"
	if year == 2026 {
		status = "Confirmed"
	}
	yearSource := "AR-27399"
	if year == 2026 {
		yearSource = "AR-FER"
	}
	fixed := func(month time.Month, day int, name string) event {
		return event{date: time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Format(time.DateOnly), kind: "National", source: yearSource, name: name, status: status}
	}
	optional := func(date, name, source, note string) event {
		return event{date: date, kind: "Optional", source: source, name: name, note: note, status: status}
	}
	movable := func(month time.Month, day int, name string) event {
		d := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
		observed := false
		if d.Weekday() == time.Tuesday || d.Weekday() == time.Wednesday {
			d = d.AddDate(0, 0, -int(d.Weekday()-time.Monday))
			observed = true
		} else if d.Weekday() == time.Thursday || d.Weekday() == time.Friday {
			d = d.AddDate(0, 0, int(time.Monday-d.Weekday()+7)%7)
			observed = true
		}
		// The weekend authority has not designated Saturday/Sunday transfers
		// for 2027–2030; keep those statutory dates until published.
		source := "AR-27399"
		if year == 2026 {
			source = "AR-FER"
		}
		return event{date: d.Format(time.DateOnly), kind: "National", source: source, name: name, observed: observed, status: status}
	}
	easter := easterSunday(year)
	out := []event{
		fixed(time.January, 1, "Año Nuevo"),
		{date: easter.AddDate(0, 0, -48).Format(time.DateOnly), kind: "National", source: yearSource, name: "Carnaval", status: status},
		{date: easter.AddDate(0, 0, -47).Format(time.DateOnly), kind: "National", source: yearSource, name: "Carnaval", status: status},
		fixed(time.March, 24, "Día Nacional de la Memoria por la Verdad y la Justicia"),
		fixed(time.April, 2, "Día del Veterano y de los Caídos en la Guerra de Malvinas"),
		{date: easter.AddDate(0, 0, -2).Format(time.DateOnly), kind: "National", source: yearSource, name: "Viernes Santo", status: status},
		fixed(time.May, 1, "Día del Trabajo"),
		fixed(time.May, 25, "Día de la Revolución de Mayo"),
		movable(time.June, 17, "Paso a la Inmortalidad del General Don Martín Miguel de Güemes"),
		fixed(time.June, 20, "Paso a la Inmortalidad del General Don Manuel Belgrano"),
		fixed(time.July, 9, "Día de la Independencia"),
		movable(time.August, 17, "Paso a la Inmortalidad del General Don José de San Martín"),
		movable(time.October, 12, "Día del Respeto a la Diversidad Cultural"),
		movable(time.November, 20, "Día de la Soberanía Nacional"),
		fixed(time.December, 8, "Día de la Inmaculada Concepción de María"),
		fixed(time.December, 25, "Navidad"),
		optional(easter.AddDate(0, 0, -3).Format(time.DateOnly), "Jueves Santo", yearSource, "Día no laborable conforme a la Ley 27.399; su otorgamiento queda a criterio del empleador."),
	}
	if year == 2026 {
		out = append(out,
			optional("2026-03-23", "Día no laborable con fines turísticos", "AR-164", "Establecido por la Resolución JGM 164/2025, art. 1."),
			optional("2026-07-10", "Día no laborable con fines turísticos", "AR-164", "Establecido por la Resolución JGM 164/2025, art. 1."),
			optional("2026-12-07", "Día no laborable con fines turísticos", "AR-164", "Establecido por la Resolución JGM 164/2025, art. 1."),
			event{date: "2026-11-09", kind: "National", source: "AR-1103", name: "Visita de Su Santidad el Papa León XIV", status: "Confirmed"},
		)
	}
	return mergeSameDate(out)
}
