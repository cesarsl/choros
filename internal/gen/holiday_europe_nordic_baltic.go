package main

import (
	"fmt"
	"time"
)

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
	r := rules{year, easterSunday(year), "DK-LOV"}
	return []event{
		r.fixed("01-01", "Nytårsdag"),
		r.easterDay(-3, "Skærtorsdag"),
		r.easterDay(-2, "Langfredag"),
		r.easterDay(0, "Påskedag"),
		r.easterDay(1, "Anden påskedag"),
		r.easterDay(39, "Kristi himmelfartsdag"),
		r.easterDay(49, "Pinsedag"),
		r.easterDay(50, "Anden pinsedag"),
		r.fixed("12-25", "Juledag"),
		r.fixed("12-26", "Anden juledag"),
	}
}

func finland(year int) []event {
	r := rules{year, easterSunday(year), "FI-FIN"}
	return []event{
		r.fixed("01-01", "Uudenvuodenpäivä"),
		r.fixed("01-06", "Loppiainen"),
		r.easterDay(-2, "Pitkäperjantai"),
		r.easterDay(0, "Pääsiäispäivä"),
		r.easterDay(1, "2. pääsiäispäivä"),
		r.fixed("05-01", "Vappu"),
		r.easterDay(39, "Helatorstai"),
		r.easterDay(49, "Helluntaipäivä"),
		r.on(saturdayFrom(year, time.June, 20), "Juhannuspäivä"),
		r.on(saturdayFrom(year, time.October, 31), "Pyhäinpäivä"),
		r.fixed("12-06", "Itsenäisyyspäivä"),
		r.fixed("12-25", "Joulupäivä"),
		r.fixed("12-26", "Tapaninpäivä"),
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
	r := rules{year, easterSunday(year), "SE-SFS"}
	return []event{
		r.fixed("01-01", "Nyårsdagen"),
		r.fixed("01-06", "Trettondedag jul"),
		r.easterDay(-2, "Långfredagen"),
		r.easterDay(0, "Påskdagen"),
		r.easterDay(1, "Annandag påsk"),
		r.fixed("05-01", "Första maj"),
		r.easterDay(39, "Kristi himmelfärdsdag"),
		r.easterDay(49, "Pingstdagen"),
		r.fixed("06-06", "Sveriges nationaldag"),
		r.on(saturdayFrom(year, time.June, 20), "Midsommardagen"),
		r.on(saturdayFrom(year, time.October, 31), "Alla helgons dag"),
		r.fixed("12-25", "Juldagen"),
		r.fixed("12-26", "Annandag jul"),
	}
}

// Estonia statutory public holidays under Pühade ja tähtpäevade seadus (§ 1–2).
func estonia(year int) []event {
	r := rules{year, easterSunday(year), "EE-PETS"}
	return []event{
		r.fixed("01-01", "uusaasta"),
		r.fixed("02-24", "iseseisvuspäev"),
		r.easterDay(-2, "suur reede"),
		r.easterDay(0, "ülestõusmispühade 1. püha"),
		r.fixed("05-01", "kevadpüha"),
		r.easterDay(49, "nelipühade 1. püha"),
		r.fixed("06-23", "võidupüha"),
		r.fixed("06-24", "jaanipäev"),
		r.fixed("08-20", "taasiseseisvumispäev"),
		r.fixed("12-24", "jõululaupäev"),
		r.fixed("12-25", "esimene jõulupüha"),
		r.fixed("12-26", "teine jõulupüha"),
	}
}

// Lithuania statutory public holidays under Labour Code Art. 123 (16 days).
func lithuania(year int) []event {
	r := rules{year, easterSunday(year), "LT-DK"}
	return mergeSameDate([]event{
		r.fixed("01-01", "Naujųjų metų diena"),
		r.fixed("02-16", "Lietuvos valstybės atkūrimo diena"),
		r.fixed("03-11", "Lietuvos nepriklausomybės atkūrimo diena"),
		r.easterDay(0, "Velykų diena"),
		r.easterDay(1, "Antroji Velykų diena"),
		r.fixed("05-01", "Tarptautinė darbo diena"),
		r.on(nthWeekday(year, time.May, time.Sunday, 1), "Motinos diena"),
		r.on(nthWeekday(year, time.June, time.Sunday, 1), "Tėvo diena"),
		r.fixed("06-24", "Rasos ir Joninių diena"),
		r.fixed("07-06", "Valstybės diena"),
		r.fixed("08-15", "Žolinė"),
		r.fixed("11-01", "Visų Šventųjų diena"),
		r.fixed("11-02", "Mirusiųjų atminimo (Vėlinių) diena"),
		r.fixed("12-24", "Kūčių diena"),
		r.fixed("12-25", "Kalėdų pirmoji diena"),
		r.fixed("12-26", "Kalėdų antroji diena"),
	})
}

// Latvia statutory public holidays under "Par svētku, atceres un atzīmējamām dienām".
// If May 4 or November 18 falls on a Saturday or Sunday, the following Monday is
// also a statutory day off (Observed: true).
func latvia(year int) []event {
	r := rules{year, easterSunday(year), "LV-SAD"}
	raw := []event{
		r.fixed("01-01", "Jaungada diena"),
		r.easterDay(-2, "Lielā Piektdiena"),
		r.easterDay(0, "Pirmās Lieldienas"),
		r.easterDay(1, "Otrās Lieldienas"),
		r.fixed("05-01", "Darba svētki"),
		r.fixed("05-04", "Latvijas Republikas Neatkarības atjaunošanas diena"),
		r.on(nthWeekday(year, time.May, time.Sunday, 2), "Mātes diena"),
		r.easterDay(49, "Vasarsvētki"),
		r.fixed("06-23", "Līgo diena"),
		r.fixed("06-24", "Jāņu diena"),
		r.fixed("11-18", "Latvijas Republikas Proklamēšanas diena"),
		r.fixed("12-24", "Ziemassvētku vakars"),
		r.fixed("12-25", "Pirmie Ziemassvētki"),
		r.fixed("12-26", "Otrie Ziemassvētki"),
		r.fixed("12-31", "Vecgada diena"),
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
