package main

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// swissDays maps the days in the SECO table to German, French and Italian labels.
// An empty label means that no canton using that language lists the day.
var swissDays = map[string][3]string{
	"new-year":      {"Neujahrstag", "Nouvel an", "Capodanno"},
	"berchtold":     {"Berchtoldstag", "Saint-Berchtold", ""},
	"epiphany":      {"", "", "Epifania"},
	"neuchatel":     {"", "Instauration de la République", ""},
	"joseph":        {"Josephstag", "Saint-Joseph", ""},
	"fahrt":         {"Fahrtsfest", "", ""},
	"good-friday":   {"Karfreitag", "Vendredi saint", ""},
	"easter-monday": {"Ostermontag", "Lundi de Pâques", "Lunedì di Pasqua"},
	"labour":        {"Tag der Arbeit", "Fête du travail", ""},
	"ascension":     {"Auffahrt", "Ascension", "Ascensione"},
	"whit-monday":   {"Pfingstmontag", "Lundi de Pentecôte", ""},
	"corpus":        {"Fronleichnam", "Fête-Dieu", ""},
	"national":      {"Bundesfeiertag", "Fête nationale", "Festa nazionale"},
	"assumption":    {"Maria Himmelfahrt", "Assomption", "Assunzione"},
	"geneva-fast":   {"", "Jeûne genevois", ""},
	"fast-monday":   {"", "Lundi du Jeûne fédéral", ""},
	"all-saints":    {"Allerheiligen", "Toussaint", "Ognissanti"},
	"immaculate":    {"Maria Empfängnis", "Immaculée Conception", ""},
	"christmas":     {"Weihnachtstag", "Noël", "Natale"},
	"stephen":       {"Stephanstag", "Saint-Etienne", "Santo Stefano"},
	"geneva-31-dec": {"", "Restauration de la République", ""},
}

// swissCantons lists the cantonal days that SECO treats like Sundays under
// article 20a of the Labour Act. August 1 applies everywhere and is added by
// swissCanton.
var swissCantons = map[string]string{
	"CH-AG": "new-year berchtold good-friday easter-monday ascension whit-monday corpus assumption all-saints immaculate christmas stephen",
	"CH-AI": "new-year good-friday easter-monday ascension whit-monday corpus christmas stephen",
	"CH-AR": "new-year good-friday easter-monday ascension whit-monday christmas stephen",
	"CH-BE": "new-year berchtold good-friday easter-monday ascension whit-monday christmas stephen",
	"CH-BL": "new-year good-friday easter-monday labour ascension whit-monday christmas stephen",
	"CH-BS": "new-year good-friday easter-monday labour ascension whit-monday christmas stephen",
	"CH-FR": "new-year berchtold good-friday easter-monday ascension whit-monday corpus assumption all-saints immaculate christmas stephen",
	"CH-GE": "new-year good-friday easter-monday ascension whit-monday geneva-fast christmas geneva-31-dec",
	"CH-GL": "new-year fahrt good-friday easter-monday ascension all-saints christmas stephen",
	"CH-GR": "new-year good-friday easter-monday ascension whit-monday christmas stephen",
	"CH-JU": "new-year good-friday easter-monday labour ascension whit-monday corpus christmas",
	"CH-LU": "new-year good-friday ascension corpus assumption all-saints christmas stephen",
	"CH-NE": "new-year berchtold neuchatel good-friday labour ascension corpus christmas stephen",
	"CH-NW": "new-year good-friday ascension corpus assumption all-saints immaculate christmas",
	"CH-OW": "new-year good-friday ascension corpus assumption all-saints immaculate christmas",
	"CH-SG": "new-year good-friday easter-monday ascension whit-monday all-saints christmas stephen",
	"CH-SH": "new-year good-friday easter-monday labour ascension whit-monday christmas stephen",
	"CH-SO": "new-year good-friday labour ascension corpus assumption all-saints christmas",
	"CH-SZ": "new-year joseph good-friday ascension corpus assumption all-saints christmas",
	"CH-TG": "new-year berchtold good-friday easter-monday ascension whit-monday christmas stephen",
	"CH-TI": "new-year epiphany easter-monday ascension assumption all-saints christmas stephen",
	"CH-UR": "new-year good-friday ascension corpus assumption all-saints immaculate christmas",
	"CH-VD": "new-year berchtold good-friday easter-monday ascension whit-monday fast-monday christmas",
	"CH-VS": "new-year joseph ascension corpus assumption all-saints immaculate christmas",
	"CH-ZG": "new-year good-friday ascension corpus assumption all-saints immaculate christmas",
	"CH-ZH": "new-year good-friday easter-monday labour ascension whit-monday christmas stephen",
}

// swissLanguage returns the swissDays label index for a canton. Cantons with
// several official languages use the most widely spoken one.
func swissLanguage(canton string) int {
	switch canton {
	case "CH-FR", "CH-GE", "CH-JU", "CH-NE", "CH-VD", "CH-VS":
		return 1
	case "CH-TI":
		return 2
	}
	return 0
}

// swissDate returns the date of a day in swissDays, in time.DateOnly form.
func swissDate(day string, year int) string {
	easter := func(offset int) string {
		return easterSunday(year).AddDate(0, 0, offset).Format(time.DateOnly)
	}
	fixed := func(monthDay string) string { return fmt.Sprintf("%d-%s", year, monthDay) }
	septemberSunday := func(n, offset int) string {
		first := time.Date(year, time.September, 1, 0, 0, 0, 0, time.UTC)
		sunday := first.AddDate(0, 0, (7-int(first.Weekday()))%7+7*(n-1))
		return sunday.AddDate(0, 0, offset).Format(time.DateOnly)
	}
	switch day {
	case "new-year":
		return fixed("01-01")
	case "berchtold":
		return fixed("01-02")
	case "epiphany":
		return fixed("01-06")
	case "neuchatel":
		return fixed("03-01")
	case "joseph":
		return fixed("03-19")
	case "fahrt":
		return glarusFahrt(year)
	case "good-friday":
		return easter(-2)
	case "easter-monday":
		return easter(1)
	case "labour":
		return fixed("05-01")
	case "ascension":
		return easter(39)
	case "whit-monday":
		return easter(50)
	case "corpus":
		return easter(60)
	case "national":
		return fixed("08-01")
	case "assumption":
		return fixed("08-15")
	case "geneva-fast":
		// Thursday after the first Sunday of September.
		return septemberSunday(1, 4)
	case "fast-monday":
		// Monday after the third Sunday of September.
		return septemberSunday(3, 1)
	case "all-saints":
		return fixed("11-01")
	case "immaculate":
		return fixed("12-08")
	case "christmas":
		return fixed("12-25")
	case "stephen":
		return fixed("12-26")
	case "geneva-31-dec":
		return fixed("12-31")
	}
	panic("unknown Swiss holiday " + day)
}

// glarusFahrt returns the first Thursday of April, or the second when the first
// falls in Holy Week. It matches the dates published by Glarus for 2026 to 2029.
func glarusFahrt(year int) string {
	date, _ := time.Parse(time.DateOnly, nthWeekday(year, time.April, time.Thursday, 1))
	if date.Equal(easterSunday(year).AddDate(0, 0, -3)) {
		date = date.AddDate(0, 0, 7)
	}
	return date.Format(time.DateOnly)
}

// swissException applies the notes that SECO attaches to its table. It reports
// whether the day exists in that year, and a note when it does not cover the
// whole canton or the whole day.
func swissException(canton, day string, year int) (note string, ok bool) {
	christmas := time.Date(year, time.December, 25, 0, 0, 0, 0, time.UTC).Weekday()
	switch canton {
	case "CH-AG":
		if !slices.Contains([]string{"new-year", "good-friday", "ascension", "christmas"}, day) {
			return "Nur in einzelnen Bezirken oder Gemeinden", true
		}
	case "CH-FR":
		switch day {
		case "corpus", "assumption", "all-saints", "immaculate":
			return "Communes à population majoritairement catholique romaine", true
		case "berchtold", "easter-monday", "whit-monday", "stephen":
			return "Communes à population majoritairement évangélique réformée", true
		}
	case "CH-SO":
		switch day {
		case "labour":
			return "Nur nachmittags", true
		case "corpus", "assumption", "all-saints":
			return "Ausgenommen Bezirk Bucheggberg", true
		}
	case "CH-NE":
		switch day {
		case "corpus":
			return "Commune du Landeron", true
		case "berchtold", "stephen":
			date, _ := time.Parse(time.DateOnly, swissDate(day, year))
			return "", date.Weekday() == time.Monday
		}
	case "CH-AI", "CH-AR":
		// In AI the rule is that December 26 must not create three rest days in
		// a row, which happens in the same years as the AR rule.
		if day == "stephen" {
			return "", christmas != time.Monday && christmas != time.Friday
		}
	}
	return "", true
}

func switzerland(year int) []event {
	return []event{rules{year: year, source: "CH-SECO"}.on(swissDate("national", year), swissDays["national"][0])}
}

// swissCanton returns the SECO calendar of one canton. Days that cover only part
// of the canton or part of the day are Optional entries with a note.
func swissCanton(canton string, year int) []event {
	r := rules{year: year, source: "CH-SECO"}
	language := swissLanguage(canton)
	out := []event{r.on(swissDate("national", year), swissDays["national"][language])}
	for day := range strings.FieldsSeq(swissCantons[canton]) {
		note, ok := swissException(canton, day, year)
		if !ok {
			continue
		}
		name := swissDays[day][language]
		if name == "" {
			panic("missing label for " + day + " in " + canton)
		}
		e := r.on(swissDate(day, year), name)
		e.kind = "Regional"
		if note != "" {
			e.kind, e.note = "Optional", note
		}
		out = append(out, e)
	}
	slices.SortFunc(out, func(a, b event) int { return strings.Compare(a.date, b.date) })
	return out
}
