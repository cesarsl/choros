package names_test

import (
	"testing"

	"github.com/tabularium-orbis/choros/names"
	"github.com/tabularium-orbis/choros/timezone"
)

func TestTimezoneCityFallbackCoversCatalog(t *testing.T) {
	for _, loc := range names.SupportedLocales() {
		for _, z := range timezone.All() {
			city, ok := names.TimezoneCity(z.ID, loc)
			if !ok || city == "" {
				t.Errorf("TimezoneCity(%s, %s) = (%q, %v), want a non-empty city", z.ID, loc, city, ok)
			}
		}
	}
}

func TestTimezoneCityEnglishRoundTrip(t *testing.T) {
	for _, z := range timezone.All() {
		city, ok := names.TimezoneCity(z.ID, "en")
		if !ok {
			t.Fatalf("TimezoneCity(%s, en) missing", z.ID)
		}
		byName, ok := names.TimezoneCityByName(city, "en")
		if !ok || byName.ID != z.ID {
			t.Errorf("TimezoneCityByName(%q, en) = (%s, %v), want %s", city, byName.ID, ok, z.ID)
		}
	}
}

func TestTimezoneCityRoundTripAllLocales(t *testing.T) {
	for _, loc := range names.SupportedLocales() {
		for _, z := range timezone.All() {
			city, ok := names.TimezoneCity(z.ID, loc)
			if !ok {
				continue
			}
			byName, ok := names.TimezoneCityByName(city, loc)
			if !ok || byName.ID != z.ID {
				t.Errorf("%s: TimezoneCityByName(%q) = (%s, %v), want %s", loc, city, byName.ID, ok, z.ID)
			}
		}
	}
}

func TestTimezoneCityDerivedAndExplicit(t *testing.T) {
	tests := []struct {
		id, loc, want string
	}{
		{"Europe/Vienna", "en", "Vienna"},
		{"Australia/Sydney", "en", "Sydney"},
		{"America/Toronto", "en", "Toronto"},
		{"America/Argentina/Buenos_Aires", "en", "Buenos Aires"},
		{"Europe/Vienna", "pt", "Viena"},
		{"America/New_York", "pt", "Nova York"},
		{"Asia/Calcutta", "en", "Kolkata"},
		{"Europe/Vienna", "en-GB", "Vienna"},
		{"Europe/Vienna", "en-ZZ", "Vienna"},
	}
	for _, tc := range tests {
		got, ok := names.TimezoneCity(timezone.ID(tc.id), tc.loc)
		if !ok || got != tc.want {
			t.Errorf("TimezoneCity(%s, %s) = (%q, %v), want %q", tc.id, tc.loc, got, ok, tc.want)
		}
	}
}

func TestTimezoneCityDerivedReverseLookups(t *testing.T) {
	if z, ok := names.TimezoneCityByName("Vienna", "en"); !ok || z.ID != "Europe/Vienna" {
		t.Errorf("TimezoneCityByName(Vienna, en) = (%s, %v), want Europe/Vienna", z.ID, ok)
	}
	if z, ok := names.TimezoneCityByName("vienna", "en-GB"); !ok || z.ID != "Europe/Vienna" {
		t.Errorf("TimezoneCityByName(vienna, en-GB) = (%s, %v), want Europe/Vienna", z.ID, ok)
	}
	if z, ok := names.TimezoneCityByAnyName("Sydney"); !ok || z.ID != "Australia/Sydney" {
		t.Errorf("TimezoneCityByAnyName(Sydney) = (%s, %v), want Australia/Sydney", z.ID, ok)
	}
	if z, ok := names.TimezoneCityByAnyName("Vienna"); !ok || z.ID != "Europe/Vienna" {
		t.Errorf("TimezoneCityByAnyName(Vienna) = (%s, %v), want Europe/Vienna", z.ID, ok)
	}
	if z, ok := names.TimezoneCityByAnyName("Viena"); !ok || z.ID != "Europe/Vienna" {
		t.Errorf("TimezoneCityByAnyName(Viena) = (%s, %v), want Europe/Vienna (explicit pt name)", z.ID, ok)
	}
}

func TestTimezoneCityNegatives(t *testing.T) {
	tests := []struct {
		id  string
		loc string
	}{
		{"Europe/Vienna", "xx"},
		{"Europe/Vienna", ""},
		{"Europe/Vienna", "e1"},
		{"Europe/Vienna", "-en"},
		{"Mars/Olympus_Mons", "en"},
		{"Mars/Olympus_Mons", "pt"},
		{"UTC", "en"},
		{"Etc/UTC", "en"},
		{"UTC", "pt"},
		{"Etc/UTC", "pt"},
	}
	for _, tc := range tests {
		if city, ok := names.TimezoneCity(timezone.ID(tc.id), tc.loc); ok {
			t.Errorf("TimezoneCity(%s, %q) = (%q, true), want false", tc.id, tc.loc, city)
		}
	}
	if _, ok := names.TimezoneCityByName("Vienna", "xx"); ok {
		t.Error("TimezoneCityByName(Vienna, xx) ok = true, want false")
	}
	if _, ok := names.TimezoneCityByAnyName("Olympus Mons"); ok {
		t.Error("TimezoneCityByAnyName(Olympus Mons) ok = true, want false")
	}
}
