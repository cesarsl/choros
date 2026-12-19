package holidays_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/holidays"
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
	if holidays.Coverage("XX") != nil || holidays.ByCountry("XX", 2026) != nil || holidays.BySubdivision("US-CA", 2026) != nil || holidays.BySubdivision("BR-ZZ", 2026) != nil || holidays.ByCountry(choros.BR, 1900) != nil {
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
	for year, ascension := range map[int]string{2026: "05-14", 2027: "05-06", 2028: "05-25", 2029: "05-10", 2030: "05-30"} {
		wantStatus := holidays.Calculated
		if year <= 2027 {
			wantStatus = holidays.Confirmed
		}
		entries := holidays.ByCountry(choros.DE, year)
		if len(entries) != 9 || !slices.ContainsFunc(entries, func(h holidays.Holiday) bool {
			return h.EnglishName() == "Ascension Day" && h.Date.Format("01-02") == ascension && h.Status == wantStatus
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

func TestGermanLaenderAndBrazilianUFs(t *testing.T) {
	var zero holidays.Calendar
	if zero.String() != "" || zero.Country() != "" || zero.Subdivision() != "" || zero.Coverage() != nil || zero.Sources() != nil || zero.Holidays(2026) != nil || zero.IsHoliday(time.Now()) {
		t.Fatal("non-empty zero Calendar")
	}
	if holidays.ForCountry("br").String() != "BR" || holidays.ForSubdivision("de-by").String() != "DE-BY" {
		t.Fatal("unexpected Calendar.String() normalization")
	}
	if _, ok := zero.NextHoliday(time.Now()); ok {
		t.Fatal("zero NextHoliday")
	}
	if unsupported := holidays.ForSubdivision("US-CA"); unsupported.Country() != choros.US || unsupported.Subdivision() != "US-CA" || unsupported.Coverage() != nil || unsupported.Sources() != nil {
		t.Fatalf("unexpected US-CA calendar: %+v", unsupported)
	}

	deSubs := subdivision.Of(choros.DE)
	if len(deSubs) != 16 {
		t.Fatalf("expected 16 DE Länder, got %d", len(deSubs))
	}
	wantDECounts := map[subdivision.Code]int{
		"DE-BB": 12, "DE-BE": 10, "DE-BW": 12, "DE-BY": 12,
		"DE-HB": 10, "DE-HE": 10, "DE-HH": 10, "DE-MV": 11,
		"DE-NI": 10, "DE-NW": 11, "DE-RP": 11, "DE-SH": 10,
		"DE-SL": 12, "DE-SN": 11, "DE-ST": 11, "DE-TH": 11,
	}
	for _, s := range deSubs {
		cal := holidays.ForSubdivision(s.Code)
		if !slices.Equal(cal.Coverage(), []int{2026, 2027, 2028, 2029, 2030}) {
			t.Fatalf("%s coverage: %v", s.Code, cal.Coverage())
		}
		sources := cal.Sources()
		if len(sources) == 0 {
			t.Fatalf("%s missing sources", s.Code)
		}
		for _, year := range cal.Coverage() {
			want := wantDECounts[s.Code]
			if s.Code == "DE-BE" && year == 2028 {
				want = 11 // 75th anniversary of June 17, 1953
			}
			list := cal.Holidays(year)
			if len(list) != want {
				t.Fatalf("%s %d: got %d holidays, want %d", s.Code, year, len(list), want)
			}
			for _, h := range list {
				if h.Country != choros.DE || h.Subdivision != s.Code || h.EnglishName() == h.Name {
					t.Fatalf("%s %d: bad entry %+v (en=%q)", s.Code, year, h, h.EnglishName())
				}
				if !slices.ContainsFunc(sources, func(src holidays.Source) bool { return src.URL == h.Source }) {
					t.Fatalf("%s %d: missing source %s", s.Code, year, h.Source)
				}
			}
		}
	}
	if !holidays.ForSubdivision("DE-BY").IsHoliday(time.Date(2026, 1, 6, 0, 0, 0, 0, time.UTC)) ||
		holidays.ForSubdivision("DE-BY").IsHoliday(time.Date(2026, 8, 15, 0, 0, 0, 0, time.UTC)) ||
		!holidays.ForSubdivision("DE-SL").IsHoliday(time.Date(2026, 8, 15, 0, 0, 0, 0, time.UTC)) ||
		!holidays.ForSubdivision("DE-SN").IsHoliday(time.Date(2026, 11, 18, 0, 0, 0, 0, time.UTC)) ||
		!holidays.ForSubdivision("DE-BE").IsHoliday(time.Date(2028, 6, 17, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("unexpected German Land holiday checks")
	}

	brSubs := subdivision.Of(choros.BR)
	if len(brSubs) != 27 {
		t.Fatalf("expected 27 BR UFs, got %d", len(brSubs))
	}
	for _, s := range brSubs {
		cal := holidays.ForSubdivision(s.Code)
		if !cal.HasCoverage(2026) {
			t.Fatalf("%s missing 2026 coverage", s.Code)
		}
		list := cal.Holidays(2026)
		if len(list) < 10 {
			t.Fatalf("%s: expected at least 10 national holidays, got %d", s.Code, len(list))
		}
		sources := cal.Sources()
		for _, h := range list {
			if h.Country != choros.BR || h.Subdivision != s.Code || h.Type == holidays.Optional {
				t.Fatalf("%s: unexpected entry %+v", s.Code, h)
			}
			if h.Name != "Corpus Christi" && h.EnglishName() == h.Name {
				t.Fatalf("%s: missing English translation for %q", s.Code, h.Name)
			}
			if !slices.ContainsFunc(sources, func(src holidays.Source) bool { return src.URL == h.Source }) {
				t.Fatalf("%s: source %s not in cal.Sources()", s.Code, h.Source)
			}
		}
	}
	// Spot-check key Brazilian regional rules.
	if !holidays.ForSubdivision("BR-ES").IsHoliday(time.Date(2026, 4, 13, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("BR-ES missing Nossa Senhora da Penha (Easter + 8)")
	}
	if !holidays.ForSubdivision("BR-RJ").IsHoliday(time.Date(2026, 2, 17, 0, 0, 0, 0, time.UTC)) ||
		holidays.ForSubdivision("BR-SP").IsHoliday(time.Date(2026, 2, 17, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("Carnaval Tuesday should be regional holiday in BR-RJ but not BR-SP")
	}
	scHolidays := holidays.BySubdivision("BR-SC", 2026)
	for _, wantDate := range []string{"2026-08-16", "2026-11-29"} {
		if !slices.ContainsFunc(scHolidays, func(h holidays.Holiday) bool {
			return h.Date.Format(time.DateOnly) == wantDate && h.Observed && h.Type == holidays.Regional
		}) {
			t.Fatalf("BR-SC missing Sunday-shifted holiday on %s", wantDate)
		}
	}
	if len(holidays.BySubdivision("BR-RO", 2026)) != 11 || holidays.ForSubdivision("BR-RO").IsHoliday(time.Date(2026, 6, 18, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("BR-RO should only include Jan 4 plus 10 national holidays (ADI 3940)")
	}
}
