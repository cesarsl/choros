package holidays_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
)

// cyprusMaltaDates lists the expected "MM-DD" dates per country and year. The
// literals come from the Central Bank of Cyprus schedules and Malta's Cap. 252.
var cyprusMaltaDates = []struct {
	country choros.Alpha2
	year    int
	dates   string
}{
	{choros.CY, 2026, "01-01 01-06 02-23 03-25 04-01 04-10 04-13 04-14 05-01 06-01 08-15 10-01 10-28 12-25 12-26"},
	{choros.CY, 2027, "01-01 01-06 03-15 03-25 04-01 04-30 05-01 05-03 05-04 06-21 08-15 10-01 10-28 12-25 12-26"},
	{choros.CY, 2028, "01-01 01-06 02-28 03-25 04-01 04-14 04-17 04-18 05-01 06-05 08-15 10-01 10-28 12-25 12-26"},
	{choros.MT, 2026, "01-01 02-10 03-19 03-31 04-03 05-01 06-07 06-29 08-15 09-08 09-21 12-08 12-13 12-25"},
	{choros.MT, 2027, "01-01 02-10 03-19 03-26 03-31 05-01 06-07 06-29 08-15 09-08 09-21 12-08 12-13 12-25"},
}

func sortedDates(country choros.Alpha2, year int) []string {
	var out []string
	for _, h := range holidays.ByCountry(country, year) {
		out = append(out, h.Date.Format("01-02"))
	}
	slices.Sort(out)
	return out
}

func TestCyprusMaltaDates(t *testing.T) {
	for _, tc := range cyprusMaltaDates {
		want := strings.Fields(tc.dates)
		if got := sortedDates(tc.country, tc.year); !slices.Equal(got, want) {
			t.Errorf("%s %d dates = %v, want %v", tc.country, tc.year, got, want)
		}
	}
}

func TestCyprusMaltaCoverage(t *testing.T) {
	want := []int{2026, 2027, 2028, 2029, 2030}
	for _, c := range []choros.Alpha2{choros.CY, choros.MT} {
		if got := holidays.Coverage(c); !slices.Equal(got, want) {
			t.Errorf("%s coverage = %v, want %v", c, got, want)
		}
	}
}

func TestCyprusStatus(t *testing.T) {
	for _, year := range []int{2026, 2027, 2028, 2029, 2030} {
		want := holidays.Calculated
		if year <= 2028 {
			want = holidays.Confirmed
		}
		for _, h := range holidays.ByCountry(choros.CY, year) {
			if h.Status != want {
				t.Errorf("CY %s %q status = %q, want %q", h.Date.Format("2006-01-02"), h.Name, h.Status, want)
			}
		}
	}
}

func TestMaltaStatus(t *testing.T) {
	for _, year := range []int{2026, 2027, 2028, 2029, 2030} {
		for _, h := range holidays.ByCountry(choros.MT, year) {
			if h.Status != holidays.Calculated {
				t.Errorf("MT %s %q status = %q, want calculated", h.Date.Format("2006-01-02"), h.Name, h.Status)
			}
		}
	}
}

func TestCyprusEasterTuesdayIsBankHoliday(t *testing.T) {
	date := time.Date(2026, time.April, 14, 0, 0, 0, 0, time.UTC)
	var found *holidays.Holiday
	for _, h := range holidays.ByCountry(choros.CY, 2026) {
		if h.Date.Equal(date) {
			found = &h
			break
		}
	}
	if found == nil {
		t.Fatal("CY 2026-04-14 entry missing")
	}
	if found.Type != holidays.Bank {
		t.Errorf("CY 2026-04-14 type = %q, want %q", found.Type, holidays.Bank)
	}
	ok, err := holidays.ForCountry(choros.CY).IsBusinessDay(date)
	if err != nil {
		t.Fatalf("CY IsBusinessDay(2026-04-14) error: %v", err)
	}
	if ok {
		t.Error("CY IsBusinessDay(2026-04-14) = true, want false")
	}
}

func TestCyprusMaltaNoObservedEntries(t *testing.T) {
	for _, c := range []choros.Alpha2{choros.CY, choros.MT} {
		for _, year := range holidays.Coverage(c) {
			for _, h := range holidays.ByCountry(c, year) {
				if h.Observed {
					t.Errorf("%s %s %q is observed, want none", c, h.Date.Format("2006-01-02"), h.Name)
				}
			}
		}
	}
}

func TestCyprusMaltaEnglishNames(t *testing.T) {
	for _, c := range []choros.Alpha2{choros.CY, choros.MT} {
		for _, year := range holidays.Coverage(c) {
			for _, h := range holidays.ByCountry(c, year) {
				en := h.EnglishName()
				if en == "" {
					t.Errorf("%s %s %q has empty EnglishName", c, h.Date.Format("2006-01-02"), h.Name)
				}
				if en == h.Name && h.Name != "Sette Giugno" {
					t.Errorf("%s %s %q has no English translation", c, h.Date.Format("2006-01-02"), h.Name)
				}
			}
		}
	}
}
