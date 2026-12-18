package main

import (
	"fmt"
	"time"
)

// These sources are reviewed legislation and annual publications. They are
// separate from the rolling feeds downloaded by fetchCalendars.
var reviewedSources = map[string]calendarSource{
	"PT-234":  {"PT", "https://diariodarepublica.pt/dr/detalhe/lei/8-2016-74007209", "2016-04-01"},
	"DE-2026": {"DE", "https://www.bundesbank.de/resource/blob/764518/84d26dc9e3e0cc1e6e3042290df060ff/472B63F073F071307366337C94F8C870/feiertage-in-deutschland-1-data.pdf", ""},
	"DE-2027": {"DE", "https://www.bundesbank.de/resource/blob/764518/3629a4cd43381209f860d4e5a190fede/472B63F073F071307366337C94F8C870/feiertage-in-deutschland-1-data.pdf", ""},
	"BR-SP":   {"BR", "https://www.al.sp.gov.br/repositorio/legislacao/lei/1997/compilacao-lei-9497-05.03.1997.html", "1997-03-05"},
	"BR-BA":   {"BR", "https://www.feiradesantana.ba.gov.br/servico.asp?id=20&link=segov%2Fferiados.asp", ""},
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
		return event{date: fmt.Sprintf("%d-%s", year, md), kind: "National", source: "PT-234", name: name}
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

func reviewedCalendars(br []event) map[string]map[int][]event {
	areas := map[string]map[int][]event{"PT": {}, "DE": {}}
	for year := 2026; year <= 2030; year++ {
		areas["PT"][year] = portugal(year)
	}
	// Nationwide public holidays only. TARGET and individual Land closures
	// have separate tables in the Bundesbank publications.
	for year, movable := range map[int][4]string{
		2026: {"04-03", "04-06", "05-14", "05-25"},
		2027: {"03-26", "03-29", "05-06", "05-17"},
	} {
		dates := map[string]string{
			"01-01":    "Neujahr",
			movable[0]: "Karfreitag",
			movable[1]: "Ostermontag",
			"05-01":    "Tag der Arbeit",
			movable[2]: "Christi Himmelfahrt",
			movable[3]: "Pfingstmontag",
			"10-03":    "Tag der Deutschen Einheit",
			"12-25":    "Erster Weihnachtstag",
			"12-26":    "Zweiter Weihnachtstag",
		}
		for md, name := range dates {
			areas["DE"][year] = append(areas["DE"][year], event{date: fmt.Sprintf("%d-%s", year, md), name: name, source: fmt.Sprintf("DE-%d", year), kind: "National"})
		}
	}
	// Federal optional leave does not transfer to state calendars.
	for region, extra := range map[string]event{
		"BR-SP": {date: "2026-07-09", name: "Revolução Constitucionalista"},
		"BR-BA": {date: "2026-07-02", name: "Independência da Bahia"},
	} {
		extra.source, extra.kind = region, "Regional"
		events := []event{extra}
		for _, e := range br {
			if e.kind == "National" && e.date[:4] == "2026" {
				events = append(events, e)
			}
		}
		areas[region] = map[int][]event{2026: events}
	}
	return areas
}
