package holidays_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/holidays"
	"github.com/cesarsl/choros/preferences"
	"github.com/cesarsl/choros/subdivision"
)

func TestCatalog(t *testing.T) {
	for _, c := range []choros.Alpha2{choros.BR, choros.FR, choros.GB, choros.US} {
		years := holidays.Coverage(c)
		if !slices.Contains(years, 2026) || !slices.IsSorted(years) {
			t.Fatalf("%s: coverage %v", c, years)
		}
		for _, year := range years {
			list := holidays.ByCountry(c, year)
			if len(list) == 0 {
				t.Fatalf("empty %s %d", c, year)
			}
			var previous time.Time
			for _, h := range list {
				if h.Country != c || h.Date.Year() != year || h.Status != holidays.Confirmed || !h.Date.After(previous) || !slices.ContainsFunc(holidays.Sources(c), func(s holidays.Source) bool { return s.URL == h.Source }) {
					t.Fatalf("invalid entry %+v", h)
				}
				if holidays.IsHoliday(c, h.Date) != (h.Type != holidays.Optional) {
					t.Fatalf("unexpected holiday classification %+v", h)
				}
				previous = h.Date
			}
			list[0].Name = ""
			if holidays.ByCountry(c, year)[0].Name == "" {
				t.Fatal("mutable catalog")
			}
		}
	}
	if holidays.Coverage("XX") != nil || holidays.ByCountry("XX", 2026) != nil || holidays.BySubdivision("BR-RJ", 2026) != nil || holidays.ByCountry(choros.BR, 1900) != nil {
		t.Fatal("unsupported coverage")
	}
}

func TestBrazil(t *testing.T) {
	events := holidays.ByCountry(choros.BR, 2026)
	if len(events) != 19 {
		t.Fatal(len(events))
	}
	for _, h := range events {
		switch h.Date.Format("01-02") {
		case "10-28":
			t.Fatal("superseded date")
		case "02-18":
			if h.Type != holidays.Optional || !strings.Contains(h.Note, "14 horas") {
				t.Fatal(h)
			}
		}
	}
	if !slices.ContainsFunc(events, func(h holidays.Holiday) bool {
		return h.Date.Format("01-02") == "10-30" && h.Observed && h.Type == holidays.Optional && strings.Contains(h.Source, "outubro")
	}) {
		t.Fatal("missing amendment")
	}
	local := time.Date(2026, 12, 25, 23, 0, 0, 0, time.FixedZone("BRT", -3*3600))
	if !holidays.IsHoliday(choros.BR, local) || holidays.IsHoliday(choros.BR, local.UTC()) {
		t.Fatal("wrong civil date")
	}
	if _, ok := holidays.NextHoliday(choros.BR, time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC)); ok {
		t.Fatal("crossed coverage gap")
	}
}

func TestRegionalBankHolidays(t *testing.T) {
	date := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	if holidays.IsHoliday(choros.GB, date) {
		t.Fatal("Scotland-only holiday in UK calendar")
	}
	scotland := holidays.BySubdivision("GB-SCT", 2026)
	if !slices.ContainsFunc(scotland, func(h holidays.Holiday) bool {
		return h.Date == date && h.Subdivision == "GB-SCT" && h.Type == holidays.Bank
	}) {
		t.Fatal("missing Scottish holiday")
	}
	for _, h := range holidays.ByCountry(choros.GB, 2026) {
		if !slices.ContainsFunc(scotland, func(s holidays.Holiday) bool { return s.Date == h.Date }) {
			t.Fatal("missing common holiday", h)
		}
	}
}

func TestObservedAndNext(t *testing.T) {
	start := time.Date(2027, 12, 24, 12, 0, 0, 0, time.UTC)
	h, ok := holidays.NextHoliday(choros.US, start)
	if !ok || h.Date.Format(time.DateOnly) != "2027-12-31" || !h.Observed || h.Type != holidays.Government {
		t.Fatal(h)
	}
	if next, ok := holidays.NextHoliday(choros.US, h.Date); !ok || next.Date.Format(time.DateOnly) != "2028-01-17" {
		t.Fatal(next)
	}
	if !holidays.IsHoliday(choros.FR, time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("missing Easter Monday")
	}
}

func ExampleIsHoliday() {
	start := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)
	next := preferences.AddBusinessDaysFunc(choros.BR, start, 1, func(t time.Time) bool { return holidays.IsHoliday(choros.BR, t) })
	fmt.Println(next.Format(time.DateOnly))
	// Output: 2026-12-28
}

func TestExpandedCoverage(t *testing.T) {
	for year, easter := range map[int]string{2026: "04-05", 2027: "03-28", 2028: "04-16", 2029: "04-01", 2030: "04-21"} {
		entries := holidays.ByCountry(choros.PT, year)
		if len(entries) != 13 {
			t.Fatalf("PT %d: %d dates", year, len(entries))
		}
		if !slices.ContainsFunc(entries, func(h holidays.Holiday) bool {
			return h.EnglishName() == "Easter Sunday" && h.Date.Format("01-02") == easter && h.Status == holidays.Calculated
		}) {
			t.Fatal(year, easter)
		}
	}
	for year, ascension := range map[int]string{2026: "05-14", 2027: "05-06"} {
		entries := holidays.ByCountry(choros.DE, year)
		if len(entries) != 9 || !slices.ContainsFunc(entries, func(h holidays.Holiday) bool {
			return h.EnglishName() == "Ascension Day" && h.Date.Format("01-02") == ascension && h.Status == holidays.Confirmed
		}) {
			t.Fatal(year, entries)
		}
	}
	for _, tc := range []struct {
		region subdivision.Code
		day    int
	}{{"BR-BA", 2}, {"BR-SP", 9}} {
		entries := holidays.BySubdivision(tc.region, 2026)
		if len(entries) != 11 {
			t.Fatal(tc.region, entries)
		}
		for _, h := range entries {
			if h.Country != choros.BR || h.Subdivision != tc.region || h.Type == holidays.Optional {
				t.Fatal(h)
			}
			if h.Type == holidays.Regional && (h.Date.Month() != 7 || h.Date.Day() != tc.day || holidays.IsHoliday(choros.BR, h.Date) || h.EnglishName() == h.Name) {
				t.Fatal(h)
			}
		}
	}
}
