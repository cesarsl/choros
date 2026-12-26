package main

import (
	"fmt"
	"time"
)

// Czech Republic statutory holidays under Act No. 245/2000 Coll. (13 days, no weekend substitution).
func czechia(year int) []event {
	r := rules{year, easterSunday(year), "CZ-245"}
	return []event{
		r.fixed("01-01", "Den obnovy samostatného českého státu"),
		r.easterDay(-2, "Velký pátek"),
		r.easterDay(1, "Velikonoční pondělí"),
		r.fixed("05-01", "Svátek práce"),
		r.fixed("05-08", "Den vítězství"),
		r.fixed("07-05", "Den slovanských věrozvěstů Cyrila a Metoděje"),
		r.fixed("07-06", "Den upálení mistra Jana Husa"),
		r.fixed("09-28", "Den české státnosti"),
		r.fixed("10-28", "Den vzniku samostatného československého státu"),
		r.fixed("11-17", "Den boje za svobodu a demokracii"),
		r.fixed("12-24", "Štědrý den"),
		r.fixed("12-25", "1. svátek vánoční"),
		r.fixed("12-26", "2. svátek vánoční"),
	}
}

// Hungary statutory public holidays under Act I of 2012 § 102(1), including
// December 24 (Szenteste) added permanently by Act LXXII of 2026 (effective 2026-11-14).
func hungary(year int) []event {
	r := rules{year, easterSunday(year), "HU-MT"}
	return []event{
		r.fixed("01-01", "Újév"),
		r.fixed("03-15", "Nemzeti ünnep"),
		r.easterDay(-2, "Nagypéntek"),
		r.easterDay(1, "Húsvéthétfő"),
		r.fixed("05-01", "A munka ünnepe"),
		r.easterDay(50, "Pünkösdhétfő"),
		r.fixed("08-20", "Az államalapítás ünnepe"),
		r.fixed("10-23", "Az 1956-os forradalom ünnepe"),
		r.fixed("11-01", "Mindenszentek"),
		r.fixed("12-24", "Szenteste"),
		r.fixed("12-25", "Karácsony"),
		r.fixed("12-26", "Karácsony másnapja"),
	}
}

// Romania statutory public holidays under Labour Code (Law 53/2003) Art. 139.
// When Orthodox Easter/Pentecost coincides with a fixed holiday (e.g. June 1 in 2026),
// both names are preserved on the single civil-date entry via Note.
func romania(year int) []event {
	r := rules{year, orthodoxEasterSunday(year), "RO-CM"}
	return mergeSameDate([]event{
		r.fixed("01-01", "Anul Nou"),
		r.fixed("01-02", "A doua zi de Anul Nou"),
		r.fixed("01-06", "Boboteaza"),
		r.fixed("01-07", "Sfântul Ioan Botezătorul"),
		r.fixed("01-24", "Ziua Unirii Principatelor Române"),
		r.easterDay(-2, "Vinerea Mare"),
		r.easterDay(0, "Paștele"),
		r.easterDay(1, "A doua zi de Paște"),
		r.fixed("05-01", "Ziua Muncii"),
		r.easterDay(49, "Rusaliile"),
		r.easterDay(50, "A doua zi de Rusalii"),
		r.fixed("06-01", "Ziua Copilului"),
		r.fixed("08-15", "Adormirea Maicii Domnului"),
		r.fixed("11-30", "Sfântul Andrei"),
		r.fixed("12-01", "Ziua Națională"),
		r.fixed("12-25", "Crăciunul"),
		r.fixed("12-26", "A doua zi de Crăciun"),
	})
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

// Greece mandatory statutory public holidays under Law 4808/2021 Art. 60.
// Customary/sector-specific days (Clean Monday, Good Friday, Whit Monday) are excluded.
func greece(year int) []event {
	r := rules{year, orthodoxEasterSunday(year), "GR-4808"}
	return mergeSameDate([]event{
		r.fixed("01-01", "Πρωτοχρονιά"),
		r.fixed("01-06", "Θεοφάνεια"),
		r.fixed("03-25", "25η Μαρτίου"),
		r.easterDay(1, "Δευτέρα του Πάσχα"),
		r.fixed("05-01", "Πρωτομαγιά"),
		r.fixed("08-15", "Κοίμηση της Θεοτόκου"),
		r.fixed("10-28", "28η Οκτωβρίου"),
		r.fixed("12-25", "Χριστούγεννα"),
		r.fixed("12-26", "Επόμενη των Χριστουγέννων"),
	})
}

// Cyprus bank holidays, as published by the Central Bank of Cyprus for 2026 to
// 2028 and calculated from the same dates afterwards. Its notes list the holidays
// that fall on a weekend without a substitute date.
//
// Easter Tuesday is a Bank entry because the securities regulator, for one, does not observe it. The bank
// schedule omits Christmas Eve, which some public bodies observe. The published
// label for both April 1 and October 28 is "Εθνική Γιορτή", so those two entries
// use their dates as names to stay distinct.
func cyprus(year int) []event {
	source, status := "CY-CBC", "Calculated"
	if year >= 2026 && year <= 2028 {
		source, status = fmt.Sprintf("CY-%d", year), "Confirmed"
	}
	r := rules{year, orthodoxEasterSunday(year), source}
	easterTuesday := r.easterDay(2, "Τρίτη της Διακαινησίμου")
	easterTuesday.kind = "Bank"
	out := []event{
		r.fixed("01-01", "Πρωτοχρονιά"),
		r.fixed("01-06", "Ημέρα των Θεοφανίων"),
		r.easterDay(-48, "Καθαρά Δευτέρα"),
		r.fixed("03-25", "Ημέρα της Ελληνικής Ανεξαρτησίας"),
		r.fixed("04-01", "1η Απριλίου"),
		r.easterDay(-2, "Μεγάλη Παρασκευή"),
		r.easterDay(1, "Δευτέρα της Διακαινησίμου"),
		easterTuesday,
		r.fixed("05-01", "Πρωτομαγιά"),
		r.easterDay(50, "Δευτέρα του Αγίου Πνεύματος"),
		r.fixed("08-15", "Κοίμηση της Θεοτόκου"),
		r.fixed("10-01", "Ημέρα της Κυπριακής Ανεξαρτησίας"),
		r.fixed("10-28", "28η Οκτωβρίου"),
		r.fixed("12-25", "Χριστούγεννα"),
		r.fixed("12-26", "Επομένη Χριστουγέννων"),
	}
	for i := range out {
		out[i].status = status
	}
	return mergeSameDate(out)
}

// Turkey national public holidays under Law 2429 and Law 6752. Religious
// holidays use the official Diyanet dates; eve dates are optional half-days.
func turkey(year int) []event {
	fixed := func(date, name, source string) event {
		return event{date: fmt.Sprintf("%d-%s", year, date), kind: "National", source: source, name: name, status: "Calculated"}
	}
	eid := func(date, name string) event {
		return event{date: fmt.Sprintf("%d-%s", year, date), kind: "National", source: "TR-DIY", name: name, status: "Confirmed"}
	}
	eve := func(date, name string) event {
		return event{date: fmt.Sprintf("%d-%s", year, date), kind: "Optional", source: "TR-2429", name: name, note: "Half-day holiday starting at 13:00 under Law 2429.", status: "Confirmed"}
	}

	// Dates are the Arife and bayram days from Diyanet's annual lists.
	ramazan := map[int]string{2026: "03-19", 2027: "03-08", 2028: "02-25", 2029: "02-13", 2030: "02-03"}[year]
	kurban := map[int]string{2026: "05-26", 2027: "05-15", 2028: "05-04", 2029: "04-23", 2030: "04-12"}[year]
	if ramazan == "" || kurban == "" {
		return nil
	}
	out := []event{
		fixed("01-01", "Yılbaşı", "TR-2429"),
		fixed("04-23", "Ulusal Egemenlik ve Çocuk Bayramı", "TR-2429"),
		fixed("05-01", "Emek ve Dayanışma Günü", "TR-2429"),
		fixed("05-19", "Atatürk’ü Anma, Gençlik ve Spor Bayramı", "TR-2429"),
		fixed("07-15", "Demokrasi ve Millî Birlik Günü", "TR-6752"),
		fixed("08-30", "Zafer Bayramı", "TR-2429"),
		fixed("10-29", "Cumhuriyet Bayramı", "TR-2429"),
		eve("10-28", "Cumhuriyet Bayramı Arifesi"),
		eve(ramazan, "Ramazan Bayramı Arifesi"),
		eve(kurban, "Kurban Bayramı Arifesi"),
	}
	for day := range 3 {
		date, _ := time.Parse(time.DateOnly, fmt.Sprintf("%d-%s", year, ramazan))
		out = append(out, eid(date.AddDate(0, 0, day+1).Format("01-02"), "Ramazan Bayramı"))
	}
	for day := range 4 {
		date, _ := time.Parse(time.DateOnly, fmt.Sprintf("%d-%s", year, kurban))
		out = append(out, eid(date.AddDate(0, 0, day+1).Format("01-02"), "Kurban Bayramı"))
	}
	merged := mergeSameDate(out)
	for i := range merged {
		if (merged[i].date == fmt.Sprintf("%d-%s", year, ramazan) || merged[i].date == fmt.Sprintf("%d-%s", year, kurban)) && merged[i].name != "Ramazan Bayramı Arifesi" && merged[i].name != "Kurban Bayramı Arifesi" {
			merged[i].note += "; Half-day holiday starting at 13:00 under Law 2429."
		}
	}
	return merged
}

// Malta national and public holidays under the National Holidays and Other Public
// Holidays Act (Cap. 252), articles 2, 3 and 5 and the Schedule. A holiday on a
// weekend adds a day of leave under article 6(c), without a substitute date.
func malta(year int) []event {
	r := rules{year, easterSunday(year), "MT-252"}
	return mergeSameDate([]event{
		r.fixed("01-01", "L-Ewwel tas-Sena"),
		r.fixed("02-10", "Il-Festa tan-Nawfraġju ta' San Pawl"),
		r.fixed("03-19", "Il-Festa ta' San Ġużepp"),
		r.easterDay(-2, "Il-Ġimgħa l-Kbira"),
		r.fixed("03-31", "Jum il-Ħelsien"),
		r.fixed("05-01", "Jum il-Ħaddiem"),
		r.fixed("06-07", "Sette Giugno"),
		r.fixed("06-29", "Il-Festa ta' San Pietru u San Pawl"),
		r.fixed("08-15", "Il-Festa ta' Santa Marija"),
		r.fixed("09-08", "Jum il-Vittorja"),
		r.fixed("09-21", "Jum l-Indipendenza"),
		r.fixed("12-08", "Il-Festa tal-Immakulata Kunċizzjoni"),
		r.fixed("12-13", "Jum ir-Repubblika"),
		r.fixed("12-25", "Il-Milied"),
	})
}

// Croatia statutory public holidays under Act NN 110/2019 (14 non-working days).
func croatia(year int) []event {
	r := rules{year, easterSunday(year), "HR-110"}
	return mergeSameDate([]event{
		r.fixed("01-01", "Nova godina"),
		r.fixed("01-06", "Bogojavljenje"),
		r.easterDay(0, "Uskrs"),
		r.easterDay(1, "Uskrsni ponedjeljak"),
		r.fixed("05-01", "Praznik rada"),
		r.fixed("05-30", "Dan državnosti"),
		r.easterDay(60, "Tijelovo"),
		r.fixed("06-22", "Dan antifašističke borbe"),
		r.fixed("08-05", "Dan pobjede i domovinske zahvalnosti"),
		r.fixed("08-15", "Velika Gospa"),
		r.fixed("11-01", "Svi sveti"),
		r.fixed("11-18", "Dan sjećanja na žrtve Domovinskog rata"),
		r.fixed("12-25", "Božić"),
		r.fixed("12-26", "Sveti Stjepan"),
	})
}

// Slovenia statutory work-free public holidays under ZPDPD (15 days).
func slovenia(year int) []event {
	r := rules{year, easterSunday(year), "SI-ZPDPD"}
	return mergeSameDate([]event{
		r.fixed("01-01", "Novo leto"),
		r.fixed("01-02", "Novo leto (2. dan)"),
		r.fixed("02-08", "Prešernov dan"),
		r.easterDay(0, "Velikonočna nedelja"),
		r.easterDay(1, "Velikonočni ponedeljek"),
		r.fixed("04-27", "Dan upora proti okupatorju"),
		r.fixed("05-01", "Praznik dela"),
		r.fixed("05-02", "Praznik dela (2. dan)"),
		r.easterDay(49, "Binkošti"),
		r.fixed("06-25", "Dan državnosti"),
		r.fixed("08-15", "Marijino vnebovzetje"),
		r.fixed("10-31", "Dan reformacije"),
		r.fixed("11-01", "Dan spomina na mrtve"),
		r.fixed("12-25", "Božič"),
		r.fixed("12-26", "Dan samostojnosti in enotnosti"),
	})
}

// Slovakia statutory non-working holidays under Act No. 241/1993 Coll. as amended.
// Sep 1 (Constitution Day) and Nov 17 (Freedom and Democracy Day) are working state
// holidays; May 8 and Sep 15 were temporarily converted to working days for 2026 only.
func slovakia(year int) []event {
	r := rules{year, easterSunday(year), "SK-241"}
	raw := []event{
		r.fixed("01-01", "Deň vzniku Slovenskej republiky"),
		r.fixed("01-06", "Zjavenie Pána"),
		r.easterDay(-2, "Veľký piatok"),
		r.easterDay(1, "Veľkonočný pondelok"),
		r.fixed("05-01", "Sviatok práce"),
		r.fixed("07-05", "Sviatok svätého Cyrila a Metoda"),
		r.fixed("08-29", "Výročie SNP"),
		r.fixed("11-01", "Sviatok všetkých svätých"),
		r.fixed("12-24", "Štedrý deň"),
		r.fixed("12-25", "Prvý sviatok vianočný"),
		r.fixed("12-26", "Druhý sviatok vianočný"),
	}
	if year != 2026 {
		raw = append(raw,
			r.fixed("05-08", "Deň víťazstva nad fašizmom"),
			r.fixed("09-15", "Sedembolestná Panna Mária"),
		)
	}
	return mergeSameDate(raw)
}
