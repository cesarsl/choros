// Package preferences provides Unicode CLDR regional defaults per country,
// including preferred language, measurement system, temperature unit, paper size,
// number separators, default calendar and numbering system, date order/format,
// clock hour cycle (12h/24h), first day of week, and weekend days.
//
// Business-day helpers use the country's weekend rules. For example,
// [AddBusinessDays] can land on a public holiday. Use [AddBusinessDaysFunc]
// for custom closures or the holidays package for bundled calendars.
package preferences

import (
	"iter"
	"slices"
	"strings"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/internal/textfold"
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

// Calendar identifies the CLDR default calendar system for a country.
type Calendar string

const (
	CalendarGregorian Calendar = "gregorian"
	CalendarBuddhist  Calendar = "buddhist"
	CalendarPersian   Calendar = "persian"
)

// NumberingSystem identifies the CLDR default decimal numbering system for a country.
type NumberingSystem string

const (
	NumberingLatin      NumberingSystem = "latn"
	NumberingArabic     NumberingSystem = "arab"
	NumberingArabicExt  NumberingSystem = "arabext"
	NumberingBengali    NumberingSystem = "beng"
	NumberingDevanagari NumberingSystem = "deva"
	NumberingMyanmar    NumberingSystem = "mymr"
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
	HourCycle         HourCycle           `json:"hour_cycle"`
	DateOrder         DateOrder           `json:"date_order"`
	DateFormat        string              `json:"date_format"`
	Calendar          Calendar            `json:"calendar"`
	NumberingSystem   NumberingSystem     `json:"numbering_system"`
	FirstDayOfWeek    time.Weekday        `json:"first_day_of_week"`
	WeekendStart      time.Weekday        `json:"weekend_start"`
	WeekendEnd        time.Weekday        `json:"weekend_end"`
}

// ByCountry returns the CLDR regional preferences for the given country in O(1) time.
func ByCountry(country choros.Alpha2) (Preferences, bool) {
	idx, ok := byCountry[country]
	if !ok {
		idx, ok = byCountry[choros.Alpha2(textfold.UpperASCII(strings.TrimSpace(string(country))))]
		if !ok {
			return Preferences{}, false
		}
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
