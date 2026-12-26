package holidays_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
	"github.com/tabularium-orbis/choros/subdivision"
)

func australiaDates(code subdivision.Code, year int) []string {
	var dates []string
	for _, h := range australiaCalendar(code).Holidays(year) {
		dates = append(dates, h.Date.Format("01-02"))
	}
	return dates
}

func australiaCalendar(code subdivision.Code) holidays.Calendar {
	if code == "AU" {
		return holidays.ForCountry(choros.AU)
	}
	return holidays.ForSubdivision(code)
}

func TestAustralia2026StatewideDates(t *testing.T) {
	want := map[subdivision.Code]string{
		"AU-ACT": "01-01 01-26 03-09 04-03 04-04 04-05 04-06 04-25 04-27 06-01 06-08 10-05 12-25 12-26 12-28",
		"AU-NSW": "01-01 01-26 04-03 04-04 04-05 04-06 04-25 04-27 06-08 10-05 12-25 12-26 12-28",
		"AU-NT":  "01-01 01-26 04-03 04-04 04-05 04-06 04-25 05-04 06-08 08-03 12-25 12-26 12-28",
		"AU-QLD": "01-01 01-26 04-03 04-04 04-05 04-06 04-25 05-04 10-05 12-25 12-26 12-28",
		"AU-SA":  "01-01 01-26 03-09 04-03 04-04 04-05 04-06 04-25 06-08 10-05 12-25 12-26 12-28",
		"AU-TAS": "01-01 01-26 03-09 04-03 04-06 04-25 06-08 12-25 12-28",
		"AU-VIC": "01-01 01-26 03-09 04-03 04-04 04-05 04-06 04-25 06-08 09-25 11-03 12-25 12-26 12-28",
		"AU-WA":  "01-01 01-26 03-02 04-03 04-05 04-06 04-25 04-27 06-01 09-28 12-25 12-26 12-28",
	}
	for code, dates := range want {
		if got := australiaDates(code, 2026); !slices.Equal(got, strings.Fields(dates)) {
			t.Errorf("%s 2026 dates = %s, want %s", code, strings.Join(got, " "), dates)
		}
	}
	if got := australiaDates("AU", 2026); !slices.Equal(got, strings.Fields("01-01 01-26 04-03 04-06 04-25 12-25 12-26 12-28")) {
		t.Errorf("AU 2026 dates = %v", got)
	}
}

func TestAustraliaAnzacAndChristmasSubstitutions(t *testing.T) {
	for _, tc := range []struct {
		code  subdivision.Code
		dates string
	}{
		{"AU-ACT", "04-25 04-27"}, {"AU-NSW", "04-25 04-27"}, {"AU-NT", "04-25"}, {"AU-QLD", "04-25"}, {"AU-SA", "04-25"}, {"AU-TAS", "04-25"}, {"AU-VIC", "04-25"}, {"AU-WA", "04-25 04-27"},
	} {
		var got []string
		for _, h := range holidays.ForSubdivision(tc.code).Holidays(2026) {
			if strings.HasPrefix(h.Date.Format("01-02"), "04-") && (h.Date.Day() == 25 || h.Date.Day() == 26 || h.Date.Day() == 27) {
				got = append(got, h.Date.Format("01-02"))
			}
		}
		if !slices.Equal(got, strings.Fields(tc.dates)) {
			t.Errorf("%s Anzac 2026 = %v, want %s", tc.code, got, tc.dates)
		}
	}
	for _, tc := range []struct {
		code  subdivision.Code
		dates string
	}{
		{"AU-ACT", "04-25 04-26"}, {"AU-NSW", "04-25 04-26"}, {"AU-NT", "04-26"}, {"AU-QLD", "04-26"},
		{"AU-SA", "04-25"}, {"AU-TAS", "04-25"}, {"AU-VIC", "04-25"}, {"AU-WA", "04-25 04-26"},
	} {
		var got []string
		for _, h := range holidays.ForSubdivision(tc.code).Holidays(2027) {
			if h.Date.Month() == 4 && h.Date.Day() >= 25 && h.Date.Day() <= 26 {
				got = append(got, h.Date.Format("01-02"))
			}
		}
		if !slices.Equal(got, strings.Fields(tc.dates)) {
			t.Errorf("%s Anzac 2027 = %v, want %s", tc.code, got, tc.dates)
		}
	}
	for _, code := range []subdivision.Code{"AU", "AU-ACT", "AU-NSW", "AU-NT", "AU-QLD", "AU-SA", "AU-TAS", "AU-VIC", "AU-WA"} {
		for year, want := range map[int]string{2026: "12-25 12-26 12-28", 2027: "12-25 12-26 12-27 12-28"} {
			var got []string
			for _, h := range australiaCalendar(code).Holidays(year) {
				d := h.Date.Format("01-02")
				if strings.HasPrefix(d, "12-") && (h.Date.Day() == 25 || h.Date.Day() == 26 || h.Date.Day() == 27 || h.Date.Day() == 28) {
					got = append(got, d)
				}
			}
			if code == "AU-TAS" && year == 2026 {
				want = "12-25 12-28"
			}
			if code == "AU-TAS" && year == 2027 {
				want = "12-25 12-27 12-28"
			}
			if !slices.Equal(got, strings.Fields(want)) {
				t.Errorf("%s Christmas/Boxing %d = %s, want %s", code, year, strings.Join(got, " "), want)
			}
		}
	}
	if got := australiaDates("AU-NSW", 2027); !slices.Contains(got, "04-26") {
		t.Errorf("NSW 2027 missing additional Anzac day: %v", got)
	}
	if got := australiaDates("AU-WA", 2027); !slices.Contains(got, "04-26") {
		t.Errorf("WA 2027 missing Anzac substitute: %v", got)
	}
}

func TestAustraliaCoverageAndEnglishNames(t *testing.T) {
	for _, code := range []string{"AU", "AU-ACT", "AU-NSW", "AU-NT", "AU-QLD", "AU-SA", "AU-TAS", "AU-VIC", "AU-WA"} {
		for year := 2026; year <= 2030; year++ {
			if !australiaCalendar(subdivision.Code(code)).HasCoverage(year) {
				t.Errorf("%s missing %d coverage", code, year)
			}
		}
	}
	if !holidays.HasCoverage(choros.AU, 2030) {
		t.Fatal("AU missing coverage")
	}
	for _, code := range []subdivision.Code{"AU", "AU-ACT", "AU-NSW", "AU-NT", "AU-QLD", "AU-SA", "AU-TAS", "AU-VIC", "AU-WA"} {
		for year := 2026; year <= 2030; year++ {
			for _, h := range australiaCalendar(code).Holidays(year) {
				if h.EnglishName() == "" {
					t.Errorf("%s %s has empty English name", code, h.Date.Format("2006-01-02"))
				}
			}
		}
	}
}
