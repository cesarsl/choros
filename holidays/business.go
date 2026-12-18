package holidays

import (
	"errors"
	"fmt"
	"time"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/preferences"
)

// ErrNoCoverage indicates that a required country or year is unavailable.
var ErrNoCoverage = errors.New("holidays: no calendar coverage")

// HasCoverage reports whether a national calendar is available for year.
func HasCoverage(country choros.Alpha2, year int) bool {
	return country.IsValid() && len(calendars[string(country)][year]) > 0
}

func checkYear(country choros.Alpha2, year int) error {
	if !HasCoverage(country, year) {
		return fmt.Errorf("%w for %s in %d", ErrNoCoverage, country, year)
	}
	return nil
}

// IsBusinessDay checks the local date against the country's weekend and
// non-optional holidays. It returns ErrNoCoverage wrapped with the missing year.
func IsBusinessDay(country choros.Alpha2, t time.Time) (bool, error) {
	if err := checkYear(country, t.Year()); err != nil {
		return false, err
	}
	return preferences.IsBusinessDay(country, t) && !IsHoliday(country, t), nil
}

// AddBusinessDays moves n working days from t, excluding the starting date.
// The starting year and every year visited must have calendar coverage.
// It preserves local clock time subject to time.AddDate normalization.
func AddBusinessDays(country choros.Alpha2, t time.Time, n int) (time.Time, error) {
	if err := checkYear(country, t.Year()); err != nil {
		return time.Time{}, err
	}
	step := 1
	if n < 0 {
		step = -1
	}
	for n != 0 {
		t = preferences.AddBusinessDays(country, t, step)
		if err := checkYear(country, t.Year()); err != nil {
			return time.Time{}, err
		}
		if !IsHoliday(country, t) {
			n -= step
		}
	}
	return t, nil
}

// BusinessDaysBetween counts working dates in [start, end), ignoring clock
// times and reading each date in its own location. Reversing the dates
// negates the count. Only years in the half-open range require coverage.
func BusinessDaysBetween(country choros.Alpha2, start, end time.Time) (int, error) {
	midnight := func(t time.Time) time.Time {
		y, m, d := t.Date()
		return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	}
	a, b := midnight(start), midnight(end)
	if a.Equal(b) {
		return 0, nil
	}
	sign := 1
	if b.Before(a) {
		a, b, sign = b, a, -1
	}
	last := b.AddDate(0, 0, -1).Year()
	excluded := 0
	for year := a.Year(); year <= last; year++ {
		if err := checkYear(country, year); err != nil {
			return 0, err
		}
		for _, e := range calendars[string(country)][year] {
			if e.kind == Optional {
				continue
			}
			date := time.Date(year, e.month, e.day, 0, 0, 0, 0, time.UTC)
			if !date.Before(a) && date.Before(b) && preferences.IsBusinessDay(country, date) {
				excluded++
			}
		}
	}
	return sign * (preferences.BusinessDaysBetween(country, a, b) - excluded), nil
}
