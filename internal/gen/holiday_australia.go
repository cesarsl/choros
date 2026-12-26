package main

import (
	"fmt"
	"time"
)

var auSource = map[string]string{
	"AU-NAT": "AU-NAT", "AU-ACT": "AU-ACT", "AU-NSW": "AU-NSW", "AU-NT": "AU-NT",
	"AU-QLD": "AU-QLD", "AU-SA": "AU-SA", "AU-TAS": "AU-TAS", "AU-VIC": "AU-VIC", "AU-WA": "AU-WA", "AU-2027": "AU-2027",
}

func auFixed(year, month, day int, name, kind, src string, observed bool) event {
	return event{date: fmt.Sprintf("%04d-%02d-%02d", year, month, day), name: name, kind: kind, source: auSource[src], observed: observed, status: "Calculated"}
}

func auEaster(year, offset int, name, kind, src string) event {
	d := easterSunday(year).AddDate(0, 0, offset)
	return event{date: d.Format(time.DateOnly), name: name, kind: kind, source: auSource[src], status: "Calculated"}
}

func auNth(year int, month time.Month, weekday time.Weekday, nth int) time.Time {
	first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	return first.AddDate(0, 0, (int(weekday)-int(first.Weekday())+7)%7+7*(nth-1))
}

func auMondayFollowing(year, month, day int) (int, int, int, bool) {
	d := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	if d.Weekday() != time.Saturday && d.Weekday() != time.Sunday {
		return 0, 0, 0, false
	}
	return int(d.AddDate(0, 0, 8-int(d.Weekday())).Month()), d.AddDate(0, 0, 8-int(d.Weekday())).Day(), 0, true
}

func australiaNational(year int) []event {
	s := "AU-NAT"
	if year == 2027 {
		s = "AU-2027"
	}
	out := []event{auFixed(year, 1, 1, "New Year's Day", "National", s, false), auFixed(year, 1, 26, "Australia Day", "National", s, false), auEaster(year, -2, "Good Friday", "National", s), auEaster(year, 1, "Easter Monday", "National", s), auFixed(year, 4, 25, "Anzac Day", "National", s, false), auFixed(year, 12, 25, "Christmas Day", "National", s, false), auFixed(year, 12, 26, "Boxing Day", "National", s, false)}
	for _, md := range [][2]int{{1, 1}, {1, 26}, {12, 25}} {
		m, d, _, ok := auMondayFollowing(year, md[0], md[1])
		if ok {
			name := map[[2]int]string{{1, 1}: "New Year's Day", {1, 26}: "Australia Day", {12, 25}: "Christmas Day"}[[2]int{md[0], md[1]}]
			out = append(out, auFixed(year, m, d, name, "National", s, true))
		}
	}
	boxing := time.Date(year, time.December, 26, 0, 0, 0, 0, time.UTC)
	if boxing.Weekday() == time.Saturday || boxing.Weekday() == time.Sunday {
		out = append(out, auFixed(year, 12, 28, "Boxing Day", "National", s, true))
	}
	return mergeSameDate(out)
}

func australianJurisdictions() []string {
	return []string{"AU-ACT", "AU-NSW", "AU-NT", "AU-QLD", "AU-SA", "AU-TAS", "AU-VIC", "AU-WA"}
}

func australiaJurisdiction(code string, year int) []event {
	src := code
	out := append([]event(nil), australiaNational(year)...)
	add := func(month time.Month, day int, name string) {
		out = append(out, auFixed(year, int(month), day, name, "Regional", src, false))
	}
	addNth := func(month time.Month, wd time.Weekday, n int, name string) {
		d := auNth(year, month, wd, n)
		add(month, d.Day(), name)
	}
	addEaster := func(offset int, name string) { out = append(out, auEaster(year, offset, name, "Regional", src)) }
	// State-specific Saturday/Sunday Easter holidays.
	switch code {
	case "AU-ACT", "AU-NSW", "AU-NT", "AU-QLD", "AU-SA", "AU-VIC":
		addEaster(-1, "Easter Saturday")
		addEaster(0, "Easter Sunday")
	case "AU-WA":
		addEaster(0, "Easter Sunday")
		if year >= 2028 {
			addEaster(-1, "Easter Saturday")
		}
	case "AU-TAS":
		if year != 2026 {
			addEaster(0, "Easter Sunday")
		}
	}
	// Common statewide holidays, with each jurisdiction's local naming and rules.
	switch code {
	case "AU-ACT":
		addNth(time.March, time.Monday, 2, "Canberra Day")
		reconciliation := time.Date(year, time.May, 27, 0, 0, 0, 0, time.UTC)
		for reconciliation.Weekday() != time.Monday {
			reconciliation = reconciliation.AddDate(0, 0, 1)
		}
		add(reconciliation.Month(), reconciliation.Day(), "Reconciliation Day")
		addNth(time.June, time.Monday, 2, "King's Birthday")
		addNth(time.October, time.Monday, 1, "Labour Day")
		if year == 2026 {
			add(time.April, 27, "Additional public holiday for Anzac Day")
		}
		if year == 2027 {
			add(time.April, 26, "Additional public holiday for Anzac Day")
		}
	case "AU-NSW":
		addNth(time.June, time.Monday, 2, "King's Birthday")
		addNth(time.October, time.Monday, 1, "Labour Day")
		if year == 2026 {
			add(time.April, 27, "Additional public holiday for Anzac Day")
		}
		if year == 2027 {
			add(time.April, 26, "Additional public holiday for Anzac Day")
		}
	case "AU-NT":
		addNth(time.May, time.Monday, 1, "May Day")
		addNth(time.June, time.Monday, 2, "King's Birthday")
		addNth(time.August, time.Monday, 1, "Picnic Day")
		if year == 2027 {
			add(time.April, 26, "Additional public holiday for Anzac Day")
		}
	// Ekka is Brisbane-only, so it is excluded from the statewide Queensland calendar.
	case "AU-QLD":
		addNth(time.May, time.Monday, 1, "Labour Day")
		addNth(time.October, time.Monday, 1, "King's Birthday")
		if year == 2027 {
			add(time.April, 26, "Additional public holiday for Anzac Day")
		}
	case "AU-SA":
		addNth(time.March, time.Monday, 2, "Adelaide Cup Day")
		addNth(time.June, time.Monday, 2, "King's Birthday")
		addNth(time.October, time.Monday, 1, "Labour Day")
		add(time.December, 26, "Proclamation Day holiday")
		if time.Date(year, time.December, 26, 0, 0, 0, 0, time.UTC).Weekday() == time.Saturday {
			add(time.December, 28, "Additional public holiday for Proclamation Day holiday")
		}
		if time.Date(year, time.December, 26, 0, 0, 0, 0, time.UTC).Weekday() == time.Sunday {
			add(time.December, 28, "Additional public holiday for Proclamation Day holiday")
		}
	case "AU-TAS":
		addNth(time.March, time.Monday, 2, "Eight Hours Day")
		addNth(time.June, time.Monday, 2, "King's Birthday")
	case "AU-VIC":
		addNth(time.March, time.Monday, 2, "Labour Day")
		addNth(time.June, time.Monday, 2, "King's Birthday")
		addNth(time.November, time.Tuesday, 1, "Melbourne Cup")
		if year == 2026 {
			add(time.September, 25, "Friday before the AFL Grand Final")
		}
	case "AU-WA":
		if year < 2028 {
			addNth(time.March, time.Monday, 1, "Labour Day")
			addNth(time.June, time.Monday, 1, "Western Australia Day")
			addNth(time.September, time.Monday, 4, "King's Birthday")
		} else {
			if year == 2029 {
				add(time.March, 19, "Labour Day")
			} else {
				addNth(time.March, time.Monday, 2, "Labour Day")
			}
			addNth(time.June, time.Monday, 2, "King's Birthday")
			addNth(time.September, time.Monday, 4, "Show Day")
			addNth(time.November, time.Monday, 2, "Western Australia Day")
		}
		if year == 2026 {
			add(time.April, 27, "Additional public holiday for Anzac Day")
		}
		if year == 2027 {
			add(time.April, 26, "Additional public holiday for Anzac Day")
		}
	}
	// Queensland and the NT replace Sunday Anzac Day with Monday in 2027.
	if year == 2027 && (code == "AU-QLD" || code == "AU-NT") {
		filtered := out[:0]
		for _, e := range out {
			if e.name != "Anzac Day" {
				filtered = append(filtered, e)
			}
		}
		out = filtered
	}
	// Tasmania substitutes Boxing Day onto Monday/Tuesday without retaining the weekend date.
	if code == "AU-TAS" {
		boxing := time.Date(year, time.December, 26, 0, 0, 0, 0, time.UTC)
		if boxing.Weekday() == time.Saturday || boxing.Weekday() == time.Sunday {
			filtered := out[:0]
			for _, e := range out {
				if e.date != boxing.Format(time.DateOnly) {
					filtered = append(filtered, e)
				}
			}
			out = filtered
		}
	}
	return mergeSameDate(out)
}
