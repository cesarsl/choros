package holidays_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
)

func TestTurkeyDates(t *testing.T) {
	want := map[int][]string{
		2026: {"01-01", "03-19", "03-20", "03-21", "03-22", "04-23", "05-01", "05-19", "05-26", "05-27", "05-28", "05-29", "05-30", "07-15", "08-30", "10-28", "10-29"},
		2027: {"01-01", "03-08", "03-09", "03-10", "03-11", "04-23", "05-01", "05-15", "05-16", "05-17", "05-18", "05-19", "07-15", "08-30", "10-28", "10-29"},
		2028: {"01-01", "02-25", "02-26", "02-27", "02-28", "04-23", "05-01", "05-04", "05-05", "05-06", "05-07", "05-08", "05-19", "07-15", "08-30", "10-28", "10-29"},
		2029: {"01-01", "02-13", "02-14", "02-15", "02-16", "04-23", "04-24", "04-25", "04-26", "04-27", "05-01", "05-19", "07-15", "08-30", "10-28", "10-29"},
		2030: {"01-01", "02-03", "02-04", "02-05", "02-06", "04-12", "04-13", "04-14", "04-15", "04-16", "04-23", "05-01", "05-19", "07-15", "08-30", "10-28", "10-29"},
	}
	if got := holidays.Coverage(choros.TR); !slices.Equal(got, []int{2026, 2027, 2028, 2029, 2030}) {
		t.Fatalf("TR coverage = %v", got)
	}
	for year, dates := range want {
		if got := sortedDates(choros.TR, year); !slices.Equal(got, dates) {
			t.Errorf("TR %d dates = %v, want %v", year, got, dates)
		}
		for _, h := range holidays.ByCountry(choros.TR, year) {
			wantStatus := holidays.Calculated
			if h.Name == "Ramazan Bayramı" || h.Name == "Kurban Bayramı" || strings.Contains(h.Name, "Arifesi") {
				wantStatus = holidays.Confirmed
			}
			if h.Status != wantStatus {
				t.Errorf("TR %s %q status = %q, want %q", h.Date.Format(time.DateOnly), h.Name, h.Status, wantStatus)
			}
			if strings.Contains(h.Name, "Arifesi") && h.Type != holidays.Optional {
				t.Errorf("TR %s %q type = %q, want optional", h.Date.Format(time.DateOnly), h.Name, h.Type)
			}
			if h.Name == "Ramazan Bayramı" || h.Name == "Kurban Bayramı" {
				if h.Type != holidays.National {
					t.Errorf("TR %s %q type = %q, want national", h.Date.Format(time.DateOnly), h.Name, h.Type)
				}
			}
		}
	}
	for _, h := range holidays.ByCountry(choros.TR, 2029) {
		if h.Date.Format(time.DateOnly) == "2029-04-23" && (!strings.Contains(h.Note, "Kurban Bayramı Arifesi") || !strings.Contains(h.Note, "Half-day holiday")) {
			t.Errorf("TR coinciding 2029-04-23 = %+v", h)
		}
	}
}

func TestTurkeyHalfDaysAndCoincidence(t *testing.T) {
	for _, date := range []string{"2026-10-28", "2026-03-19", "2026-05-26"} {
		found := false
		for _, h := range holidays.ByCountry(choros.TR, 2026) {
			if h.Date.Format(time.DateOnly) == date {
				found = true
				if h.Type != holidays.Optional || h.Status != holidays.Confirmed || h.Note != "Half-day holiday starting at 13:00 under Law 2429." {
					t.Errorf("TR half-day %s = %+v", date, h)
				}
			}
		}
		if !found {
			t.Errorf("TR half-day %s missing", date)
		}
	}
	for _, h := range holidays.ByCountry(choros.TR, 2027) {
		if h.Date.Format(time.DateOnly) == "2027-05-19" {
			if h.Type != holidays.National || !strings.Contains(h.Note, "Kurban Bayramı") {
				t.Errorf("TR coinciding May 19 = %+v", h)
			}
			return
		}
	}
	t.Error("TR 2027-05-19 missing")
}

func TestTurkeyEnglishNames(t *testing.T) {
	for _, year := range holidays.Coverage(choros.TR) {
		for _, h := range holidays.ByCountry(choros.TR, year) {
			en := h.EnglishName()
			if en == "" || en == h.Name {
				t.Errorf("TR %s %q lacks English translation (got %q)", h.Date.Format(time.DateOnly), h.Name, en)
			}
		}
	}
}
