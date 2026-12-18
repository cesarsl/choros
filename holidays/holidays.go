// Package holidays provides offline snapshots of official holiday calendars.
// Coverage is specific to each country's publishing authority. In particular,
// US dates are federal employee observances, GB dates are bank holidays,
// FR covers metropolitan France and BR follows the federal administration.
package holidays

import (
	"slices"
	"strings"
	"time"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/subdivision"
)

// Type identifies the scope of a published holiday.
type Type string

const (
	National   Type = "national"
	Regional   Type = "regional"
	Bank       Type = "bank"
	Government Type = "government"
	Optional   Type = "optional"
)

// Status distinguishes published dates from dates computed from rules.
type Status string

const (
	Confirmed   Status = "confirmed"
	Calculated  Status = "calculated"
	Provisional Status = "provisional"
)

// Source identifies a publisher's calendar. Published is the publication
// date in YYYY-MM-DD format when supplied by the publisher.
type Source struct {
	Country   choros.Alpha2 `json:"country"`
	URL       string        `json:"url"`
	Published string        `json:"published,omitempty"`
}

// Holiday is a civil date represented by midnight UTC, not a local instant.
// Name is the local-language label. Observed marks a substitute date.
// Note preserves qualifications such as partial-day hours in the source language.
type Holiday struct {
	Date        time.Time        `json:"date"`
	Name        string           `json:"name"`
	Country     choros.Alpha2    `json:"country"`
	Subdivision subdivision.Code `json:"subdivision,omitempty"`
	Type        Type             `json:"type"`
	Observed    bool             `json:"observed"`
	Note        string           `json:"note,omitempty"`
	Source      string           `json:"source"`
	Status      Status           `json:"status"`
}

type entry struct {
	month        time.Month
	day          int
	name         string
	kind         Type
	note, source string
	observed     bool
}

func (e entry) holiday(year int, region subdivision.Code) Holiday {
	s := sources[e.source]
	status := Confirmed
	if e.source == "PT-234" || e.kind == Regional {
		status = Calculated
	}
	return Holiday{Date: time.Date(year, e.month, e.day, 0, 0, 0, 0, time.UTC), Name: e.name, Country: s.Country, Subdivision: region, Type: e.kind, Observed: e.observed, Note: e.note, Source: s.URL, Status: status}
}

// Coverage returns the supported years in ascending order, or nil for an
// unsupported country.
func Coverage(country choros.Alpha2) []int {
	if !country.IsValid() {
		return nil
	}
	var years []int
	for year := range calendars[string(country)] {
		years = append(years, year)
	}
	slices.Sort(years)
	return years
}

// Sources returns the official source documents for country, sorted by URL.
func Sources(country choros.Alpha2) []Source {
	var out []Source
	for _, s := range sources {
		if s.Country == country {
			out = append(out, s)
		}
	}
	slices.SortFunc(out, func(a, b Source) int { return strings.Compare(a.URL, b.URL) })
	return out
}

func list(area string, year int, region subdivision.Code) []Holiday {
	entries := calendars[area][year]
	if len(entries) == 0 {
		return nil
	}
	out := make([]Holiday, len(entries))
	for i, e := range entries {
		out[i] = e.holiday(year, region)
	}
	return out
}

// ByCountry returns all available entries in date order, including optional
// days. For GB only dates common to all divisions are included. It returns
// nil for an unsupported country or year.
func ByCountry(country choros.Alpha2, year int) []Holiday {
	if !country.IsValid() {
		return nil
	}
	return list(string(country), year, "")
}

// BySubdivision returns UK bank holidays for GB-ENG, GB-WLS, GB-SCT and
// GB-NIR, or national and state holidays for BR-SP and BR-BA. Unsupported
// subdivisions and years return nil.
func BySubdivision(region subdivision.Code, year int) []Holiday {
	if !region.IsValid() {
		return nil
	}
	return list(string(region), year, region)
}

// IsHoliday reports whether the local date of t is a non-optional holiday.
// It returns false outside Coverage. It does not add weekends automatically.
func IsHoliday(country choros.Alpha2, t time.Time) bool {
	if !country.IsValid() {
		return false
	}
	year, month, day := t.Date()
	for _, e := range calendars[string(country)][year] {
		if e.month == month && e.day == day && e.kind != Optional {
			return true
		}
	}
	return false
}

// NextHoliday returns the first non-optional holiday strictly after t's
// local date. It stops at the first year without published coverage.
func NextHoliday(country choros.Alpha2, t time.Time) (Holiday, bool) {
	if !country.IsValid() {
		return Holiday{}, false
	}
	year, month, day := t.Date()
	for {
		entries := calendars[string(country)][year]
		if len(entries) == 0 {
			return Holiday{}, false
		}
		for _, e := range entries {
			if e.kind != Optional && (e.month > month || e.month == month && e.day > day) {
				return e.holiday(year, ""), true
			}
		}
		year++
		month, day = 0, 0
	}
}
