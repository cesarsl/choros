package holidays

import (
	"errors"
	"fmt"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/preferences"
)

// ErrNoCoverage indicates that a required calendar or year is unavailable.
var ErrNoCoverage = errors.New("holidays: no calendar coverage")

// HasCoverage reports whether c has calendar entries for year.
func (c Calendar) HasCoverage(year int) bool {
	return c.area != "" && len(calendars[c.area][year]) > 0
}

func (c Calendar) checkYear(year int) error {
	if !c.HasCoverage(year) {
		if c.label == "" {
			return fmt.Errorf("%w in %d", ErrNoCoverage, year)
		}
		return fmt.Errorf("%w for %s in %d", ErrNoCoverage, c.label, year)
	}
	return nil
}

// IsBusinessDay checks the local date against the parent country's CLDR
// weekend rules and c's non-optional holidays. It returns ErrNoCoverage
// wrapped with the missing calendar code and year.
func (c Calendar) IsBusinessDay(t time.Time) (bool, error) {
	if err := c.checkYear(t.Year()); err != nil {
		return false, err
	}
	return preferences.IsBusinessDay(c.country, t) && !c.IsHoliday(t), nil
}

// NextBusinessDay returns the first working day strictly after t in c.
// The starting year and every year visited must have calendar coverage.
func (c Calendar) NextBusinessDay(t time.Time) (time.Time, error) {
	return c.AddBusinessDays(t, 1)
}

// AddBusinessDays moves n working days from t in c, excluding the starting
// date. The starting year and every year visited must have calendar coverage.
// It preserves local clock time subject to time.AddDate normalization.
func (c Calendar) AddBusinessDays(t time.Time, n int) (time.Time, error) {
	if err := c.checkYear(t.Year()); err != nil {
		return time.Time{}, err
	}
	step := 1
	if n < 0 {
		step = -1
	}
	for n != 0 {
		t = preferences.AddBusinessDays(c.country, t, step)
		if err := c.checkYear(t.Year()); err != nil {
			return time.Time{}, err
		}
		if !c.IsHoliday(t) {
			n -= step
		}
	}
	return t, nil
}

// civilDate returns t's local date as midnight UTC, matching Holiday.Date.
func civilDate(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// Between returns the entries of c dated in [start, end) in date order,
// including optional days. It ignores clock times and reads each date in its
// own location. Reversed dates cover the same range as BusinessDaysBetween,
// [end, start), still in ascending order. Equal dates return no entries.
//
// Coverage is required for the years in the sorted half-open range. Equal
// dates require coverage for that date's year. Otherwise Between returns no
// entries and an error wrapping ErrNoCoverage.
func (c Calendar) Between(start, end time.Time) ([]Holiday, error) {
	a, b := civilDate(start), civilDate(end)
	if b.Before(a) {
		a, b = b, a
	}
	last := a.Year()
	if a.Before(b) {
		last = b.AddDate(0, 0, -1).Year()
	}
	for year := a.Year(); year <= last; year++ {
		if err := c.checkYear(year); err != nil {
			return nil, err
		}
	}
	var out []Holiday
	for year := a.Year(); year <= last; year++ {
		for _, e := range calendars[c.area][year] {
			if h := e.holiday(year, c.region); !h.Date.Before(a) && h.Date.Before(b) {
				out = append(out, h)
			}
		}
	}
	return out, nil
}

// BusinessDaysBetween counts working dates in [start, end) for c, ignoring
// clock times and reading each date in its own location. Reversing the dates
// negates the count. Coverage is required for the years in the sorted
// half-open range. Equal dates require coverage for that date's year.
func (c Calendar) BusinessDaysBetween(start, end time.Time) (int, error) {
	a, b := civilDate(start), civilDate(end)
	if a.Equal(b) {
		if err := c.checkYear(a.Year()); err != nil {
			return 0, err
		}
		return 0, nil
	}
	sign := 1
	if b.Before(a) {
		a, b, sign = b, a, -1
	}
	last := b.AddDate(0, 0, -1).Year()
	excluded := 0
	for year := a.Year(); year <= last; year++ {
		if err := c.checkYear(year); err != nil {
			return 0, err
		}
		var prevMonth time.Month
		var prevDay int
		for _, e := range calendars[c.area][year] {
			if e.kind == Optional || (e.month == prevMonth && e.day == prevDay) {
				continue
			}
			prevMonth, prevDay = e.month, e.day
			date := time.Date(year, e.month, e.day, 0, 0, 0, 0, time.UTC)
			if !date.Before(a) && date.Before(b) && preferences.IsBusinessDay(c.country, date) {
				excluded++
			}
		}
	}
	return sign * (preferences.BusinessDaysBetween(c.country, a, b) - excluded), nil
}

// HasCoverage reports whether a national calendar is available for year.
func HasCoverage(country choros.Alpha2, year int) bool {
	return ForCountry(country).HasCoverage(year)
}

// IsBusinessDay checks the local date against the country's weekend and
// non-optional national holidays. It returns ErrNoCoverage wrapped with the missing year.
func IsBusinessDay(country choros.Alpha2, t time.Time) (bool, error) {
	return ForCountry(country).IsBusinessDay(t)
}

// NextBusinessDay returns the first working day strictly after t using
// country's national calendar. The starting year and every year visited must
// have calendar coverage.
func NextBusinessDay(country choros.Alpha2, t time.Time) (time.Time, error) {
	return ForCountry(country).NextBusinessDay(t)
}

// AddBusinessDays moves n working days from t using country's national
// calendar, excluding the starting date. The starting year and every year
// visited must have calendar coverage.
func AddBusinessDays(country choros.Alpha2, t time.Time, n int) (time.Time, error) {
	return ForCountry(country).AddBusinessDays(t, n)
}

// Between returns the national entries for country dated in [start, end),
// including optional days. See [Calendar.Between].
func Between(country choros.Alpha2, start, end time.Time) ([]Holiday, error) {
	return ForCountry(country).Between(start, end)
}

// BusinessDaysBetween counts national working dates in [start, end), ignoring
// clock times and reading each date in its own location. Reversing the dates
// negates the count. Coverage is required for the years in the sorted
// half-open range. Equal dates require coverage for that date's year.
func BusinessDaysBetween(country choros.Alpha2, start, end time.Time) (int, error) {
	return ForCountry(country).BusinessDaysBetween(start, end)
}
