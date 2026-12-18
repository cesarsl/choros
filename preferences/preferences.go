// Package preferences provides Unicode CLDR regional defaults per country,
// including preferred language, measurement system, temperature unit, paper size,
// number separators, default calendar and numbering system, date order/format,
// clock hour cycle (12h/24h), first day of week, and weekend days.
// Postal code patterns are sourced from choros/address (Google libaddressinput).
package preferences

import (
	"iter"
	"slices"
	"time"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/address"
)

// MeasurementSystem identifies the default measurement system for a country.
type MeasurementSystem string

const (
	MeasurementMetric MeasurementSystem = "metric"
	MeasurementUS     MeasurementSystem = "US"
	MeasurementUK     MeasurementSystem = "UK"
)

// TemperatureUnit identifies the default temperature scale for a country.
type TemperatureUnit string

const (
	TemperatureCelsius    TemperatureUnit = "celsius"
	TemperatureFahrenheit TemperatureUnit = "fahrenheit"
)

// PaperSize identifies the default paper size for a country.
type PaperSize string

const (
	PaperA4     PaperSize = "A4"
	PaperLetter PaperSize = "US-Letter"
)

// HourCycle identifies the preferred clock format (12-hour vs 24-hour).
type HourCycle string

const (
	HourCycle12 HourCycle = "12h"
	HourCycle24 HourCycle = "24h"
)

// DateOrder identifies the component ordering in short numeric dates.
type DateOrder string

const (
	DateOrderDMY DateOrder = "DMY"
	DateOrderMDY DateOrder = "MDY"
	DateOrderYMD DateOrder = "YMD"
)

// Preferences holds CLDR regional defaults for a country or territory.
type Preferences struct {
	Country           choros.Alpha2       `json:"country"`
	PreferredLanguage choros.LanguageCode `json:"preferred_language,omitempty"`
	MeasurementSystem MeasurementSystem   `json:"measurement_system"`
	TemperatureUnit   TemperatureUnit     `json:"temperature_unit"`
	PaperSize         PaperSize           `json:"paper_size"`
	CurrencyPattern   string              `json:"currency_pattern"` // CLDR standard currency pattern for Latin digits.
	DecimalSeparator  string              `json:"decimal_separator"`
	GroupSeparator    string              `json:"group_separator"`
	PostalCodePattern string              `json:"postal_code_pattern,omitempty"`
	HourCycle         HourCycle           `json:"hour_cycle"`
	DateOrder         DateOrder           `json:"date_order"`
	DateFormat        string              `json:"date_format"`
	Calendar          string              `json:"calendar"`
	NumberingSystem   string              `json:"numbering_system"`
	FirstDayOfWeek    time.Weekday        `json:"first_day_of_week"`
	WeekendStart      time.Weekday        `json:"weekend_start"`
	WeekendEnd        time.Weekday        `json:"weekend_end"`
}

// ByCountry returns the CLDR regional preferences for the given country in O(1) time.
func ByCountry(country choros.Alpha2) (Preferences, bool) {
	idx, ok := byCountry[country]
	if !ok {
		return Preferences{}, false
	}
	return allPreferences[idx], true
}

// All returns a copy of all country regional preferences sorted by Country code.
func All() []Preferences {
	return slices.Clone(allPreferences)
}

// AllSeq returns an iterator over all country regional preferences sorted by Country code.
func AllSeq() iter.Seq[Preferences] {
	return func(yield func(Preferences) bool) {
		for _, p := range allPreferences {
			if !yield(p) {
				return
			}
		}
	}
}

// ValidatePostalCode validates code against the country's postal code regex
// by delegating to address.ValidatePostalCode (Google libaddressinput).
//
// Deprecated: Use address.ValidatePostalCode instead.
func ValidatePostalCode(country choros.Alpha2, code string) bool {
	return address.ValidatePostalCode(country, code)
}

// IsWeekend reports whether t falls on a weekend day in country according to CLDR
// weekendStart and weekendEnd (e.g. Saturday–Sunday in BR/US/DE, Friday–Saturday in IL/SA/EG).
// Defaults to Saturday–Sunday if country is unknown.
func IsWeekend(country choros.Alpha2, t time.Time) bool {
	start, end := time.Saturday, time.Sunday
	if idx, ok := byCountry[country]; ok {
		start = allPreferences[idx].WeekendStart
		end = allPreferences[idx].WeekendEnd
	}
	wd := t.Weekday()
	span := (int(end) - int(start) + 7) % 7
	offset := (int(wd) - int(start) + 7) % 7
	return offset <= span
}

// IsBusinessDay reports whether t is a regular working day (not a weekend) in country.
func IsBusinessDay(country choros.Alpha2, t time.Time) bool {
	return !IsWeekend(country, t)
}

// NextBusinessDay returns the next calendar day strictly after t that is a business day
// in country, preserving the time-of-day and timezone location of t.
func NextBusinessDay(country choros.Alpha2, t time.Time) time.Time {
	return AddBusinessDays(country, t, 1)
}

// AddBusinessDays adds n business days (positive or negative) to t, skipping country's
// CLDR weekend days and preserving time-of-day and timezone location.
func AddBusinessDays(country choros.Alpha2, t time.Time, n int) time.Time {
	return AddBusinessDaysFunc(country, t, n, nil)
}

// AddBusinessDaysFunc adds n business days (positive or negative) to t, skipping both
// country's CLDR weekend days and any date for which isHoliday returns true.
func AddBusinessDaysFunc(country choros.Alpha2, t time.Time, n int, isHoliday func(time.Time) bool) time.Time {
	if n == 0 {
		return t
	}
	step := 1
	remaining := n
	if n < 0 {
		step = -1
		remaining = -n
	}
	cur := t
	// Guard against pathological isHoliday functions that mark every day as a holiday.
	for remaining > 0 {
		cur = cur.AddDate(0, 0, step)
		if IsWeekend(country, cur) {
			continue
		}
		if isHoliday != nil && isHoliday(cur) {
			continue
		}
		remaining--
	}
	return cur
}
