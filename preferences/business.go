package preferences

import (
	"math"
	"time"

	"github.com/tabularium-orbis/choros"
)

// Bound the day offset for AddDate and the second offset for time.Time.
// Reserve room for the day of the month and final scans.
const maxWeeks = min(math.MaxInt/7-8, math.MaxInt64/(7*86400)-8)

type weekend struct {
	start  time.Weekday
	length int
}

func weekendFor(country choros.Alpha2) weekend {
	if p, ok := ByCountry(country); ok {
		return weekend{p.WeekendStart, int((p.WeekendEnd-p.WeekendStart+7)%7) + 1}
	}
	return weekend{time.Saturday, 2}
}

func (w weekend) includes(day time.Weekday) bool {
	return int((day-w.start+7)%7) < w.length
}

// IsWeekend reports whether t falls on a CLDR weekend in country.
// Unknown countries use Saturday and Sunday.
func IsWeekend(country choros.Alpha2, t time.Time) bool {
	return weekendFor(country).includes(t.Weekday())
}

// IsBusinessDay reports whether t falls outside the country's weekend.
func IsBusinessDay(country choros.Alpha2, t time.Time) bool {
	return !IsWeekend(country, t)
}

// NextBusinessDay returns the first business day strictly after t.
func NextBusinessDay(country choros.Alpha2, t time.Time) time.Time {
	return AddBusinessDays(country, t, 1)
}

// AddBusinessDays moves n working days forward or backward, excluding t.
// Zero leaves t unchanged. Like time.AddDate, it uses local calendar dates.
// It returns the zero time if the calendar day offset overflows.
func AddBusinessDays(country choros.Alpha2, t time.Time, n int) time.Time {
	if n == 0 {
		return t
	}
	w := weekendFor(country)
	step := 1
	if n < 0 {
		step = -1
	}
	// Leave at least one working day for the final scan. This also handles
	// weekend starts when n is an exact multiple of the working week.
	work := 7 - w.length
	weeks := (n - step) / work
	if weeks > maxWeeks || weeks < -maxWeeks {
		return time.Time{}
	}
	remaining := n - weeks*work
	days := weeks * 7
	day := t.Weekday()
	for remaining != 0 {
		days += step
		day = (day + time.Weekday(step) + 7) % 7
		if !w.includes(day) {
			remaining -= step
		}
	}
	// A change across the date line can remove a whole local date
	// (Pacific/Apia, 2011-12-30). Avoid returning the starting day or
	// a weekend when AddDate normalizes that missing date.
	adjusted := 0
	for offset := range 7 {
		candidate := (day + time.Weekday(offset*step) + 7) % 7
		if w.includes(candidate) {
			continue
		}
		result := t.AddDate(0, 0, days+offset*step)
		if result.Weekday() != candidate || result.Compare(t) != step {
			adjusted++
			continue
		}
		if n == step {
			return result
		}
		// The week shortcut counted missing intermediate dates. The
		// final scan already compensated for a missing target.
		if missed := w.skippedWorkdays(t, result) - adjusted; missed > 0 {
			return AddBusinessDays(country, result, step*missed)
		}
		return result
	}
	return time.Time{}
}

// skippedWorkdays visits zone transitions, avoiding a day-by-day scan.
// Compare civil dates on either side so ordinary DST gaps do not count.
func (w weekend) skippedWorkdays(start, end time.Time) int {
	if end.Before(start) {
		start, end = end, start
	}
	missed := 0
	for {
		_, next := start.ZoneBounds()
		if next.IsZero() || !next.After(start) || next.After(end) {
			return missed
		}
		before := civilDate(next.Add(-time.Nanosecond))
		after := civilDate(next)
		for d := before.AddDate(0, 0, 1); d.Before(after); d = d.AddDate(0, 0, 1) {
			if !w.includes(d.Weekday()) {
				missed++
			}
		}
		start = next
	}
}

func civilDate(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// AddBusinessDaysFunc behaves like AddBusinessDays, skipping additional dates
// for which isHoliday returns true. A nil callback skips only weekends.
// It returns the zero time after 3,660 consecutive rejected working days.
func AddBusinessDaysFunc(country choros.Alpha2, t time.Time, n int, isHoliday func(time.Time) bool) time.Time {
	if isHoliday == nil || n == 0 {
		return AddBusinessDays(country, t, n)
	}
	// Even with no holidays, the requested interval must fit.
	limit := (maxWeeks + 1) * (7 - weekendFor(country).length)
	if n > limit || n < -limit {
		return time.Time{}
	}
	step := 1
	if n < 0 {
		step = -1
	}
	rejected := 0
	for n != 0 {
		t = AddBusinessDays(country, t, step)
		if t.IsZero() {
			return time.Time{}
		}
		if isHoliday(t) {
			rejected++
			if rejected == 3660 {
				return time.Time{}
			}
			continue
		}
		rejected = 0
		n -= step
	}
	return t
}

// BusinessDaysBetween counts non-weekend dates from start (inclusive) to end
// (exclusive). Reversing the dates negates the result. Each date is read in
// its own location, ignoring clock times and daylight saving transitions.
// When both locations match, dates skipped entirely by that zone are excluded.
func BusinessDaysBetween(country choros.Alpha2, start, end time.Time) int {
	// UTC midnights give integral days even across DST and avoid the
	// roughly 290-year range limit of time.Duration.
	a, b := civilDate(start), civilDate(end)
	sign := 1
	if b.Before(a) {
		a, b, sign = b, a, -1
	}
	days := b.Unix()/86400 - a.Unix()/86400
	w := weekendFor(country)
	total := int(days/7) * (7 - w.length)
	for i := range int(days % 7) {
		if !w.includes((a.Weekday() + time.Weekday(i)) % 7) {
			total++
		}
	}
	if start.Location() == end.Location() || start.Location().String() == end.Location().String() {
		total -= w.skippedWorkdays(start, end)
	}
	return sign * total
}
