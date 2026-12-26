// Package holidays provides offline snapshots of official and statutory holiday
// calendars across 46 countries (AR, AT, AU, BE, BG, BR, CA, CH, CL, CO, CY, CZ, DE, DK,
// EE, ES, FI, FR, GB, GR, HR, HU, ID, IE, IT, JP, KR, LT, LU, LV, MT, MX, NL, NO,
// NZ, PL, PT, RO, SE, SG, SI, SK, TR, TW, US, ZA) and 113 subdivisions (AU states/territories,
// BR states, CA provinces/territories, CH cantons, DE Länder, ES autonomous
// communities/cities, and GB divisions). Coverage is specific to each country's
// publishing authority or labour statute.
//
// Use [ForCountry] or [ForSubdivision] to select a calendar. Check
// [Calendar.HasCoverage] before interpreting a false result from
// [Calendar.IsHoliday]. Business-day calculations skip weekends and
// non-optional holidays and return an error wrapping [ErrNoCoverage]
// when a required year is unavailable.
package holidays

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/internal/textfold"
	"github.com/tabularium-orbis/choros/subdivision"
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
	status       Status
}

// yearEntries and areaCalendar hold the generated calendars as static slices,
// which need no allocation during package initialization.
type yearEntries struct {
	year    int
	entries []entry
}

type areaCalendar struct {
	area  string
	years []yearEntries
}

func yearsFor(area string) []yearEntries {
	i, ok := slices.BinarySearchFunc(calendars, area, func(c areaCalendar, area string) int {
		return strings.Compare(c.area, area)
	})
	if !ok {
		return nil
	}
	return calendars[i].years
}

func entriesFor(area string, year int) []entry {
	years := yearsFor(area)
	i, ok := slices.BinarySearchFunc(years, year, func(y yearEntries, year int) int {
		return cmp.Compare(y.year, year)
	})
	if !ok {
		return nil
	}
	return years[i].entries
}

func (e entry) holiday(year int, region subdivision.Code) Holiday {
	s, _ := sources.Get(e.source)
	status := e.status
	if status == "" {
		status = Confirmed
	}
	return Holiday{
		Date:        time.Date(year, e.month, e.day, 0, 0, 0, 0, time.UTC),
		Name:        e.name,
		Country:     s.Country,
		Subdivision: region,
		Type:        e.kind,
		Observed:    e.observed,
		Note:        e.note,
		Source:      s.URL,
		Status:      status,
	}
}

// Calendar represents a national (ISO 3166-1) or regional (ISO 3166-2)
// holiday calendar. A zero or unknown Calendar has no coverage.
// Persist the code from Calendar.String, then use ForCountry or ForSubdivision
// to reconstruct the handle. Encoding the handle itself as JSON yields {}.
type Calendar struct {
	area    string
	label   string
	country choros.Alpha2
	region  subdivision.Code
}

// ForCountry returns the national holiday calendar for country.
// An unrecognized country returns a Calendar with no coverage.
func ForCountry(country choros.Alpha2) Calendar {
	c := textfold.CodeOr(country, choros.Alpha2.IsValid)
	if !c.IsValid() {
		return Calendar{label: strings.TrimSpace(string(country))}
	}
	return Calendar{area: string(c), label: string(c), country: c}
}

// ForSubdivision returns the regional holiday calendar for an ISO 3166-2
// subdivision. An unrecognized subdivision returns a Calendar with no coverage.
func ForSubdivision(region subdivision.Code) Calendar {
	r := textfold.CodeOr(region, subdivision.Code.IsValid)
	if !r.IsValid() {
		return Calendar{label: strings.TrimSpace(string(region))}
	}
	return Calendar{area: string(r), label: string(r), country: r.Country(), region: r}
}

// String returns the canonical ISO 3166-1 or ISO 3166-2 identifier for c
// (e.g. "BR", "DE-BY"), or "" if c is invalid.
func (c Calendar) String() string { return c.area }

// Country returns the ISO 3166-1 alpha-2 country code for c, or "" if invalid.
func (c Calendar) Country() choros.Alpha2 { return c.country }

// Subdivision returns the ISO 3166-2 subdivision code for a regional calendar,
// or "" for a national or invalid calendar.
func (c Calendar) Subdivision() subdivision.Code { return c.region }

// Coverage returns the supported years for c in ascending order, or nil when
// c has no calendar coverage.
func (c Calendar) Coverage() []int {
	if c.area == "" {
		return nil
	}
	byYear := yearsFor(c.area)
	if len(byYear) == 0 {
		return nil
	}
	years := make([]int, len(byYear))
	for i, y := range byYear {
		years[i] = y.year
	}
	return years
}

// Sources returns the distinct official source documents referenced by c across
// all covered years, sorted by URL.
func (c Calendar) Sources() []Source {
	if c.area == "" {
		return nil
	}
	seen := map[Source]bool{}
	var out []Source
	for _, y := range yearsFor(c.area) {
		for _, e := range y.entries {
			if s, ok := sources.Get(e.source); ok && !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	sortSources(out)
	return out
}

// Holidays returns all available entries for year in date order, including
// optional days where present. It returns nil outside Coverage.
func (c Calendar) Holidays(year int) []Holiday {
	if c.area == "" {
		return nil
	}
	entries := entriesFor(c.area, year)
	if len(entries) == 0 {
		return nil
	}
	out := make([]Holiday, len(entries))
	for i, e := range entries {
		out[i] = e.holiday(year, c.region)
	}
	return out
}

// IsHoliday reports whether the local date of t is a non-optional holiday in c.
// It returns false outside Coverage and does not include weekends automatically.
func (c Calendar) IsHoliday(t time.Time) bool {
	if c.area == "" {
		return false
	}
	year, month, day := t.Date()
	for _, e := range entriesFor(c.area, year) {
		if e.month == month && e.day == day && e.kind != Optional {
			return true
		}
	}
	return false
}

// HolidayOn returns the calendar entry for the local date of t, including optional
// days. Check Holiday.Type to tell optional days apart. The generator stores at most
// one entry per date per calendar. It returns false outside Coverage.
//
// IsHoliday answers a narrower question: it reports true only for non-optional
// entries. Use HolidayOn when a caller needs the name, type, or source of any entry
// on that date.
func (c Calendar) HolidayOn(t time.Time) (Holiday, bool) {
	if c.area == "" {
		return Holiday{}, false
	}
	year, month, day := t.Date()
	for _, e := range entriesFor(c.area, year) {
		if e.month == month && e.day == day {
			return e.holiday(year, c.region), true
		}
	}
	return Holiday{}, false
}

// NextHoliday returns the first non-optional holiday in c strictly after t's
// local date. It stops at the first year without coverage.
func (c Calendar) NextHoliday(t time.Time) (Holiday, bool) {
	if c.area == "" {
		return Holiday{}, false
	}
	year, month, day := t.Date()
	for {
		entries := entriesFor(c.area, year)
		if len(entries) == 0 {
			return Holiday{}, false
		}
		for _, e := range entries {
			if e.kind != Optional && (e.month > month || e.month == month && e.day > day) {
				return e.holiday(year, c.region), true
			}
		}
		year++
		month, day = 0, 0
	}
}

func sortSources(out []Source) {
	slices.SortFunc(out, func(a, b Source) int {
		return cmp.Or(cmp.Compare(a.URL, b.URL), cmp.Compare(a.Published, b.Published))
	})
}

// SupportedCountries returns all ISO 3166-1 alpha-2 countries with national
// holiday calendar coverage in ascending order.
func SupportedCountries() []choros.Alpha2 {
	var out []choros.Alpha2
	for _, c := range calendars {
		if !strings.Contains(c.area, "-") {
			out = append(out, choros.Alpha2(c.area))
		}
	}
	return out
}

// SupportedSubdivisions returns all ISO 3166-2 subdivisions with regional
// holiday calendar coverage in ascending order.
func SupportedSubdivisions() []subdivision.Code {
	var out []subdivision.Code
	for _, c := range calendars {
		if strings.Contains(c.area, "-") {
			out = append(out, subdivision.Code(c.area))
		}
	}
	return out
}

// Coverage returns the supported national calendar years in ascending order,
// or nil for an unsupported country.
func Coverage(country choros.Alpha2) []int {
	return ForCountry(country).Coverage()
}

// Sources returns the distinct official source documents referenced by the
// national calendar for country across all covered years, sorted by URL.
func Sources(country choros.Alpha2) []Source {
	return ForCountry(country).Sources()
}

// ByCountry returns all available national entries in date order, including
// optional days. For GB and ES only national dates common to all divisions or
// autonomous communities are included. It returns nil for an unsupported
// country or year. For regional calendars, use ForSubdivision(region).Holidays(year).
func ByCountry(country choros.Alpha2, year int) []Holiday {
	return ForCountry(country).Holidays(year)
}

// IsHoliday reports whether the local date of t is a non-optional national
// holiday. It returns false outside Coverage and does not add weekends.
func IsHoliday(country choros.Alpha2, t time.Time) bool {
	return ForCountry(country).IsHoliday(t)
}

// HolidayOn returns the national calendar entry for the local date of t in country,
// including optional days. It returns false outside Coverage. See [Calendar.HolidayOn].
func HolidayOn(country choros.Alpha2, t time.Time) (Holiday, bool) {
	return ForCountry(country).HolidayOn(t)
}

// NextHoliday returns the first non-optional national holiday strictly after
// t's local date. It stops at the first year without published coverage.
func NextHoliday(country choros.Alpha2, t time.Time) (Holiday, bool) {
	return ForCountry(country).NextHoliday(t)
}
