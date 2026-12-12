// Package preferences provides Unicode CLDR regional defaults per country,
// including preferred language, measurement system, temperature unit, paper size,
// clock hour cycle (12h/24h), first day of week, and weekend days.
package preferences

import (
	"slices"
	"time"

	"github.com/cesarsl/choros"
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
	HourCycle         HourCycle           `json:"hour_cycle"`
	DateOrder         DateOrder           `json:"date_order"`
	DateFormat        string              `json:"date_format"`
	FirstDayOfWeek    time.Weekday        `json:"first_day_of_week"`
	WeekendStart      time.Weekday        `json:"weekend_start"`
	WeekendEnd        time.Weekday        `json:"weekend_end"`
}

// ByCountry returns the CLDR regional preferences for the given country in O(1) time.
func ByCountry(country choros.Alpha2) (Preferences, bool) {
	p, ok := byCountry[country]
	return p, ok
}

// All returns a copy of all country regional preferences sorted by Country code.
func All() []Preferences {
	return slices.Clone(allPreferences)
}
