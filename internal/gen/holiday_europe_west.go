package main

import (
	"fmt"
	"time"
)

func portugal(year int) []event {
	r := rules{year, easterSunday(year), "PT-234"}
	return []event{
		r.fixed("01-01", "Ano Novo"), r.easterDay(-2, "Sexta-feira Santa"), r.easterDay(0, "Domingo de Páscoa"),
		r.fixed("04-25", "Dia da Liberdade"), r.fixed("05-01", "Dia do Trabalhador"), r.easterDay(60, "Corpo de Deus"),
		r.fixed("06-10", "Dia de Portugal"), r.fixed("08-15", "Assunção de Nossa Senhora"),
		r.fixed("10-05", "Implantação da República"), r.fixed("11-01", "Dia de Todos os Santos"),
		r.fixed("12-01", "Restauração da Independência"), r.fixed("12-08", "Imaculada Conceição"), r.fixed("12-25", "Natal"),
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

func germanLaender() []string {
	return []string{"DE-BB", "DE-BE", "DE-BW", "DE-BY", "DE-HB", "DE-HE", "DE-HH", "DE-MV", "DE-NI", "DE-NW", "DE-RP", "DE-SH", "DE-SL", "DE-SN", "DE-ST", "DE-TH"}
}

// Austria nationwide statutory holidays under Arbeitsruhegesetz § 7 Abs. 2.
func austria(year int) []event {
	r := rules{year, easterSunday(year), "AT-ARG"}
	return []event{
		r.fixed("01-01", "Neujahr"),
		r.fixed("01-06", "Heilige Drei Könige"),
		r.easterDay(1, "Ostermontag"),
		r.fixed("05-01", "Staatsfeiertag"),
		r.easterDay(39, "Christi Himmelfahrt"),
		r.easterDay(50, "Pfingstmontag"),
		r.easterDay(60, "Fronleichnam"),
		r.fixed("08-15", "Mariä Himmelfahrt"),
		r.fixed("10-26", "Nationalfeiertag"),
		r.fixed("11-01", "Allerheiligen"),
		r.fixed("12-08", "Mariä Empfängnis"),
		r.fixed("12-25", "Christtag"),
		r.fixed("12-26", "Stefanitag"),
	}
}

// Belgium nationwide statutory holidays (10 wettelijke feestdagen).
func belgium(year int) []event {
	r := rules{year, easterSunday(year), "BE-WET"}
	return []event{
		r.fixed("01-01", "Nieuwjaar"),
		r.easterDay(1, "Paasmaandag"),
		r.fixed("05-01", "Feest van de Arbeid"),
		r.easterDay(39, "Onze-Lieve-Heer-Hemelvaart"),
		r.easterDay(50, "Pinkstermaandag"),
		r.fixed("07-21", "Nationale feestdag"),
		r.fixed("08-15", "Onze-Lieve-Vrouw-Hemelvaart"),
		r.fixed("11-01", "Allerheiligen"),
		r.fixed("11-11", "Wapenstilstand"),
		r.fixed("12-25", "Kerstmis"),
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

// Luxembourg statutory public holidays under Labour Code Art. L.232-2 (11 days).
func luxembourg(year int) []event {
	r := rules{year, easterSunday(year), "LU-CT"}
	return mergeSameDate([]event{
		r.fixed("01-01", "Jour de l'an"), r.easterDay(1, "Lundi de Pâques"),
		r.fixed("05-01", "Fête du Travail"), r.fixed("05-09", "Journée de l'Europe"),
		r.easterDay(39, "Ascension"), r.easterDay(50, "Lundi de Pentecôte"),
		r.fixed("06-23", "Fête nationale"), r.fixed("08-15", "Assomption"),
		r.fixed("11-01", "Toussaint"), r.fixed("12-25", "Jour de Noël"),
		r.fixed("12-26", "Saint-Étienne"),
	})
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
