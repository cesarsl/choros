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
		if got.DecimalSeparator == "" || got.GroupSeparator == "" {
			t.Errorf("%s number separators empty: (%q, %q)", tc.country, got.DecimalSeparator, got.GroupSeparator)
		}
		if got.FirstDayOfWeek != tc.first || got.WeekendStart != tc.wkStart || got.WeekendEnd != tc.wkEnd {
			t.Errorf("%s week = (%v, %v-%v), want (%v, %v-%v)",
				tc.country, got.FirstDayOfWeek, got.WeekendStart, got.WeekendEnd, tc.first, tc.wkStart, tc.wkEnd)
		}
	}

	br, _ := preferences.ByCountry("BR")
	if br.DecimalSeparator != "," || br.GroupSeparator != "." {
		t.Errorf("BR separators = (%q, %q), want (',', '.')", br.DecimalSeparator, br.GroupSeparator)
	}
	us, _ := preferences.ByCountry("US")
	if us.DecimalSeparator != "." || us.GroupSeparator != "," {
		t.Errorf("US separators = (%q, %q), want ('.', ',')", us.DecimalSeparator, us.GroupSeparator)
	}

	postalTests := []struct {
		country choros.Alpha2
		code    string
		want    bool
	}{
		{"BR", "01310-100", true},
		{"BR", "1234", false},
		{"US", "94105", true},
		{"US", "94105-1234", true},
		{"US", "ABCDE", false},
		{"GB", "SW1A 1AA", true},
		{"IE", "D02 AF30", true},
		{"CA", "K1A 0B1", true},
		{"JP", "100-0001", true},
		{"DE", "10115", true},
		{"XX", "12345", false},
		{"BR", "", false},
	}
	for _, tc := range postalTests {
		if got := preferences.ValidatePostalCode(tc.country, tc.code); got != tc.want {
			t.Errorf("ValidatePostalCode(%q, %q) = %v, want %v", tc.country, tc.code, got, tc.want)
		}
	}

	if _, ok := preferences.ByCountry("XX"); ok {
		t.Fatal("ByCountry(XX) ok = true, want false")
	}

	all := preferences.All()
	if len(all) != 250 {
		t.Fatalf("All() len = %d, want 250", len(all))
	}

	// CLDR Calendar & NumberingSystem.
	brPrefs, _ := preferences.ByCountry(choros.BR)
	if brPrefs.Calendar != "gregorian" || brPrefs.NumberingSystem != "latn" {
		t.Fatalf("unexpected BR calendar/numbering: %+v", brPrefs)
	}
	th, ok := preferences.ByCountry(choros.TH)
	if !ok || th.Calendar != "buddhist" || th.NumberingSystem != "latn" {
		t.Fatalf("unexpected TH calendar/numbering: %+v", th)
	}
	ir, ok := preferences.ByCountry(choros.IR)
	if !ok || ir.Calendar != "persian" || ir.NumberingSystem != "arabext" {
		t.Fatalf("unexpected IR calendar/numbering: %+v", ir)
	}
	eg, ok := preferences.ByCountry(choros.EG)
	if !ok || eg.NumberingSystem != "arab" {
		t.Fatalf("unexpected EG calendar/numbering: %+v", eg)
	}
}

func FuzzValidatePostalCode(f *testing.F) {
	f.Add("BR", "01310-100")
	f.Add("US", "94105-1234")
	f.Add("GB", "SW1A 1AA")
	f.Add("XX", "12345")
	f.Fuzz(func(t *testing.T, country, code string) {
		_ = preferences.ValidatePostalCode(choros.Alpha2(country), code)
	})
}

func BenchmarkPreferencesByCountry(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := preferences.ByCountry("BR"); !ok {
			b.Fatal("expected BR")
		}
	}
}
