package main

import (
	"slices"
	"strings"
	"time"
)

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
