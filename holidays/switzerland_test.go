package holidays_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
	"github.com/tabularium-orbis/choros/subdivision"
)

// swissCantonDates lists the expected "MM-DD" dates per canton and year. GE and
// VD use the dates published by those cantons; the other cantons follow the
// SECO table of days treated like Sundays under labour law.
var swissCantonDates = []struct {
	code  subdivision.Code
	year  int
	dates string
}{
	{"CH-GE", 2026, "01-01 04-03 04-06 05-14 05-25 08-01 09-10 12-25 12-31"},
	{"CH-GE", 2027, "01-01 03-26 03-29 05-06 05-17 08-01 09-09 12-25 12-31"},
	{"CH-VD", 2026, "01-01 01-02 04-03 04-06 05-14 05-25 08-01 09-21 12-25"},
	{"CH-VD", 2027, "01-01 01-02 03-26 03-29 05-06 05-17 08-01 09-20 12-25"},
	{"CH-GL", 2026, "01-01 04-03 04-06 04-09 05-14 08-01 11-01 12-25 12-26"},
	{"CH-GL", 2027, "01-01 03-26 03-29 04-01 05-06 08-01 11-01 12-25 12-26"},
	{"CH-TI", 2026, "01-01 01-06 04-06 05-14 08-01 08-15 11-01 12-25 12-26"},
	{"CH-ZH", 2026, "01-01 04-03 04-06 05-01 05-14 05-25 08-01 12-25 12-26"},
}

func swissCantonMMDD(code subdivision.Code, year int) []string {
	var out []string
	for _, h := range holidays.ForSubdivision(code).Holidays(year) {
		out = append(out, h.Date.Format("01-02"))
	}
	slices.Sort(out)
	return out
}

func swissCantons() []subdivision.Code {
	var out []subdivision.Code
	for _, code := range holidays.SupportedSubdivisions() {
		if strings.HasPrefix(string(code), "CH-") {
			out = append(out, code)
		}
	}
	return out
}

func TestSwissCantonDates(t *testing.T) {
	for _, tc := range swissCantonDates {
		want := strings.Fields(tc.dates)
		if got := swissCantonMMDD(tc.code, tc.year); !slices.Equal(got, want) {
			t.Errorf("%s %d dates = %v, want %v", tc.code, tc.year, got, want)
		}
	}
}

func TestSwissNationalDayByCountry(t *testing.T) {
	for _, year := range holidays.Coverage(choros.CH) {
		got := holidays.ByCountry(choros.CH, year)
		if len(got) != 1 {
			t.Fatalf("CH %d has %d entries, want 1", year, len(got))
		}
		if d := got[0].Date.Format("01-02"); d != "08-01" {
			t.Errorf("CH %d date = %s, want 08-01", year, d)
		}
		if got[0].Type != holidays.National {
			t.Errorf("CH %d type = %q, want %q", year, got[0].Type, holidays.National)
		}
	}
}

func TestSwissCoverage(t *testing.T) {
	want := []int{2026, 2027, 2028, 2029, 2030}
	if got := holidays.Coverage(choros.CH); !slices.Equal(got, want) {
		t.Errorf("CH coverage = %v, want %v", got, want)
	}
	for _, code := range swissCantons() {
		for _, year := range want {
			if !holidays.ForSubdivision(code).HasCoverage(year) {
				t.Errorf("%s has no coverage for %d", code, year)
			}
		}
	}
}

func TestSwissCantonCount(t *testing.T) {
	if n := len(swissCantons()); n != 26 {
		t.Errorf("supported CH- subdivisions = %d, want 26", n)
	}
}

func TestSwissCantonNationalDay(t *testing.T) {
	for _, code := range swissCantons() {
		for _, year := range holidays.Coverage(choros.CH) {
			found := false
			for _, h := range holidays.ForSubdivision(code).Holidays(year) {
				if h.Date.Format("01-02") != "08-01" {
					continue
				}
				found = true
				if h.Type != holidays.National {
					t.Errorf("%s %d 08-01 type = %q, want %q", code, year, h.Type, holidays.National)
				}
			}
			if !found {
				t.Errorf("%s %d 08-01 entry missing", code, year)
			}
		}
	}
}

func TestSwissSolothurnAfternoonHoliday(t *testing.T) {
	date := time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC)
	var found *holidays.Holiday
	for _, h := range holidays.ForSubdivision("CH-SO").Holidays(2026) {
		if h.Date.Equal(date) {
			found = &h
			break
		}
	}
	if found == nil {
		t.Fatal("CH-SO 2026-05-01 entry missing")
	}
	if found.Type != holidays.Optional {
		t.Errorf("CH-SO 2026-05-01 type = %q, want %q", found.Type, holidays.Optional)
	}
	if found.Note != "Nur nachmittags" {
		t.Errorf("CH-SO 2026-05-01 note = %q, want %q", found.Note, "Nur nachmittags")
	}
	if holidays.ForSubdivision("CH-SO").IsHoliday(date) {
		t.Error("CH-SO IsHoliday(2026-05-01) = true, want false")
	}
}

func TestSwissZurichMayFirstHoliday(t *testing.T) {
	date := time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC)
	if !holidays.ForSubdivision("CH-ZH").IsHoliday(date) {
		t.Error("CH-ZH IsHoliday(2026-05-01) = false, want true")
	}
}

func TestSwissOptionalEntriesHaveNotes(t *testing.T) {
	for _, code := range swissCantons() {
		for _, year := range holidays.Coverage(choros.CH) {
			for _, h := range holidays.ForSubdivision(code).Holidays(year) {
				if h.Type == holidays.Optional && h.Note == "" {
					t.Errorf("%s %s %q is optional without a note", code, h.Date.Format("2006-01-02"), h.Name)
				}
			}
		}
	}
}

func TestSwissNoObservedEntries(t *testing.T) {
	codes := append([]subdivision.Code{"CH"}, swissCantons()...)
	for _, code := range codes {
		for _, year := range holidays.Coverage(choros.CH) {
			var entries []holidays.Holiday
			if code == "CH" {
				entries = holidays.ByCountry(choros.CH, year)
			} else {
				entries = holidays.ForSubdivision(code).Holidays(year)
			}
			for _, h := range entries {
				if h.Observed {
					t.Errorf("%s %s %q is observed, want none", code, h.Date.Format("2006-01-02"), h.Name)
				}
			}
		}
	}
}

func TestSwissEnglishNames(t *testing.T) {
	codes := append([]subdivision.Code{"CH"}, swissCantons()...)
	for _, code := range codes {
		for _, year := range holidays.Coverage(choros.CH) {
			var entries []holidays.Holiday
			if code == "CH" {
				entries = holidays.ByCountry(choros.CH, year)
			} else {
				entries = holidays.ForSubdivision(code).Holidays(year)
			}
			for _, h := range entries {
				en := h.EnglishName()
				if en == "" {
					t.Errorf("%s %s %q has empty EnglishName", code, h.Date.Format("2006-01-02"), h.Name)
				}
				if en == h.Name && h.Name != "Ascension" {
					t.Errorf("%s %s %q has no English translation", code, h.Date.Format("2006-01-02"), h.Name)
				}
			}
		}
	}
}
