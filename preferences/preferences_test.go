package preferences_test

import (
	"testing"
	"time"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/preferences"
)

func TestPreferences(t *testing.T) {
	tests := []struct {
		country choros.Alpha2
		lang    choros.LanguageCode
		meas    preferences.MeasurementSystem
		temp    preferences.TemperatureUnit
		paper   preferences.PaperSize
		hour    preferences.HourCycle
		order   preferences.DateOrder
		first   time.Weekday
		wkStart time.Weekday
		wkEnd   time.Weekday
	}{
		{"BR", "pt", preferences.MeasurementMetric, preferences.TemperatureCelsius, preferences.PaperA4, preferences.HourCycle24, preferences.DateOrderDMY, time.Sunday, time.Saturday, time.Sunday},
		{"US", "en", preferences.MeasurementUS, preferences.TemperatureFahrenheit, preferences.PaperLetter, preferences.HourCycle12, preferences.DateOrderMDY, time.Sunday, time.Saturday, time.Sunday},
		{"GB", "en", preferences.MeasurementUK, preferences.TemperatureCelsius, preferences.PaperA4, preferences.HourCycle24, preferences.DateOrderDMY, time.Monday, time.Saturday, time.Sunday},
		{"CA", "en", preferences.MeasurementMetric, preferences.TemperatureCelsius, preferences.PaperLetter, preferences.HourCycle12, preferences.DateOrderYMD, time.Sunday, time.Saturday, time.Sunday},
		{"JP", "ja", preferences.MeasurementMetric, preferences.TemperatureCelsius, preferences.PaperA4, preferences.HourCycle24, preferences.DateOrderYMD, time.Sunday, time.Saturday, time.Sunday},
		{"DE", "de", preferences.MeasurementMetric, preferences.TemperatureCelsius, preferences.PaperA4, preferences.HourCycle24, preferences.DateOrderDMY, time.Monday, time.Saturday, time.Sunday},
		{"IL", "he", preferences.MeasurementMetric, preferences.TemperatureCelsius, preferences.PaperA4, preferences.HourCycle24, preferences.DateOrderDMY, time.Sunday, time.Friday, time.Saturday},
		{"CH", "de", preferences.MeasurementMetric, preferences.TemperatureCelsius, preferences.PaperA4, preferences.HourCycle24, preferences.DateOrderDMY, time.Monday, time.Saturday, time.Sunday},
		{"XK", "sq", preferences.MeasurementMetric, preferences.TemperatureCelsius, preferences.PaperA4, preferences.HourCycle24, preferences.DateOrderDMY, time.Monday, time.Saturday, time.Sunday},
	}

	for _, tc := range tests {
		got, ok := preferences.ByCountry(tc.country)
		if !ok {
			t.Fatalf("ByCountry(%q) ok = false, want true", tc.country)
		}
		if got.PreferredLanguage != tc.lang {
			t.Errorf("%s PreferredLanguage = %q, want %q", tc.country, got.PreferredLanguage, tc.lang)
		}
		if got.MeasurementSystem != tc.meas {
			t.Errorf("%s MeasurementSystem = %q, want %q", tc.country, got.MeasurementSystem, tc.meas)
		}
		if got.TemperatureUnit != tc.temp {
			t.Errorf("%s TemperatureUnit = %q, want %q", tc.country, got.TemperatureUnit, tc.temp)
		}
		if got.PaperSize != tc.paper {
			t.Errorf("%s PaperSize = %q, want %q", tc.country, got.PaperSize, tc.paper)
		}
		if got.HourCycle != tc.hour {
			t.Errorf("%s HourCycle = %q, want %q", tc.country, got.HourCycle, tc.hour)
		}
		if got.DateOrder != tc.order || got.DateFormat == "" {
			t.Errorf("%s Date = (%q, %q), want order %q", tc.country, got.DateOrder, got.DateFormat, tc.order)
		}
		if got.FirstDayOfWeek != tc.first || got.WeekendStart != tc.wkStart || got.WeekendEnd != tc.wkEnd {
			t.Errorf("%s week = (%v, %v-%v), want (%v, %v-%v)",
				tc.country, got.FirstDayOfWeek, got.WeekendStart, got.WeekendEnd, tc.first, tc.wkStart, tc.wkEnd)
		}
	}

	if _, ok := preferences.ByCountry("XX"); ok {
		t.Fatal("ByCountry(XX) ok = true, want false")
	}

	all := preferences.All()
	if len(all) != 250 {
		t.Fatalf("All() len = %d, want 250", len(all))
	}
}

func BenchmarkPreferencesByCountry(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, ok := preferences.ByCountry("BR"); !ok {
			b.Fatal("expected BR")
		}
	}
}
