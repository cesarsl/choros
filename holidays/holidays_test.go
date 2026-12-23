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

func TestCatalog(t *testing.T) {
	for _, c := range []choros.Alpha2{choros.BR, choros.ES, choros.FR, choros.GB, choros.JP, choros.SG, choros.US} {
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
				// Brazil's 2027 national holidays are calculated until the MGI ordinance is published.
				status := holidays.Confirmed
				if c == choros.BR && year == 2027 {
					status = holidays.Calculated
				}
				if h.Country != c || h.Date.Year() != year || h.Status != status || !h.Date.After(previous) || !slices.ContainsFunc(holidays.Sources(c), func(s holidays.Source) bool { return s.URL == h.Source }) {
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
	if holidays.Coverage("XX") != nil || holidays.ByCountry("XX", 2026) != nil || holidays.ForSubdivision("US-CA").Holidays(2026) != nil || holidays.ForSubdivision("BR-ZZ").Holidays(2026) != nil || holidays.ByCountry(choros.BR, 1900) != nil {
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
	scotland := holidays.ForSubdivision("GB-SCT").Holidays(2026)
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
		entries := holidays.ForSubdivision(tc.region).Holidays(2026)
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

	deSubs := subdivision.ByCountry(choros.DE)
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

	brSubs := subdivision.ByCountry(choros.BR)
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
	scHolidays := holidays.ForSubdivision("BR-SC").Holidays(2026)
	for _, wantDate := range []string{"2026-08-16", "2026-11-29"} {
		if !slices.ContainsFunc(scHolidays, func(h holidays.Holiday) bool {
			return h.Date.Format(time.DateOnly) == wantDate && h.Observed && h.Type == holidays.Regional
		}) {
			t.Fatalf("BR-SC missing Sunday-shifted holiday on %s", wantDate)
		}
	}
	if len(holidays.ForSubdivision("BR-RO").Holidays(2026)) != 11 || holidays.ForSubdivision("BR-RO").IsHoliday(time.Date(2026, 6, 18, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("BR-RO should only include Jan 4 plus 10 national holidays (ADI 3940)")
	}
}

func TestSpainCanadaJapan(t *testing.T) {
	// Japan: Cabinet Office Confirmed schedule 2021–2027.
	jp := holidays.ForCountry(choros.JP)
	if !slices.Equal(jp.Coverage(), []int{2021, 2022, 2023, 2024, 2025, 2026, 2027}) {
		t.Fatalf("JP coverage: %v", jp.Coverage())
	}
	jp2026 := jp.Holidays(2026)
	if len(jp2026) != 18 {
		t.Fatalf("JP 2026: got %d holidays, want 18", len(jp2026))
	}
	for _, h := range jp2026 {
		if h.EnglishName() == h.Name {
			t.Fatalf("JP 2026 missing English name for %+v", h)
		}
	}
	if !slices.ContainsFunc(jp2026, func(h holidays.Holiday) bool {
		return h.Date.Format(time.DateOnly) == "2026-05-06" && h.Observed && h.EnglishName() == "Substitute Holiday"
	}) {
		t.Fatal("JP 2026 missing May 6 Substitute Holiday")
	}
	if !slices.ContainsFunc(jp2026, func(h holidays.Holiday) bool {
		return h.Date.Format(time.DateOnly) == "2026-09-22" && !h.Observed && h.EnglishName() == "Citizen's Holiday"
	}) {
		t.Fatal("JP 2026 missing Sept 22 Citizen's Holiday")
	}
	if !jp.IsHoliday(time.Date(2027, 3, 22, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("JP 2027 missing Vernal Equinox substitute on 2027-03-22")
	}

	// Spain: BOE Confirmed schedule 2026–2027 (national + 19 autonomous communities/cities).
	es := holidays.ForCountry(choros.ES)
	if !slices.Equal(es.Coverage(), []int{2026, 2027}) {
		t.Fatalf("ES coverage: %v", es.Coverage())
	}
	if len(es.Holidays(2026)) != 8 || len(es.Holidays(2027)) != 9 {
		t.Fatalf("unexpected ES national counts: 2026=%d 2027=%d", len(es.Holidays(2026)), len(es.Holidays(2027)))
	}
	esRegions := []subdivision.Code{
		"ES-AN", "ES-AR", "ES-AS", "ES-CB", "ES-CE", "ES-CL", "ES-CM", "ES-CN", "ES-CT",
		"ES-EX", "ES-GA", "ES-IB", "ES-MC", "ES-MD", "ES-ML", "ES-NC", "ES-PV", "ES-RI", "ES-VC",
	}
	for _, code := range esRegions {
		cal := holidays.ForSubdivision(code)
		if !slices.Equal(cal.Coverage(), []int{2026, 2027}) {
			t.Fatalf("%s coverage: %v", code, cal.Coverage())
		}
		for _, year := range []int{2026, 2027} {
			list := cal.Holidays(year)
			want := 12
			if code == "ES-CN" {
				want = 11
			}
			if len(list) != want {
				t.Fatalf("%s %d: got %d holidays, want %d", code, year, len(list), want)
			}
			for _, h := range list {
				if h.Status != holidays.Confirmed || h.Subdivision != code {
					t.Fatalf("%s %d: bad entry %+v", code, year, h)
				}
				if h.Name != "Corpus Christi" && h.EnglishName() == h.Name {
					t.Fatalf("%s %d: missing English translation for %q", code, year, h.Name)
				}
			}
		}
	}
	if !holidays.ForSubdivision("ES-MD").IsHoliday(time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)) ||
		holidays.ForSubdivision("ES-CT").IsHoliday(time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)) ||
		!holidays.ForSubdivision("ES-CT").IsHoliday(time.Date(2026, 9, 11, 0, 0, 0, 0, time.UTC)) ||
		!holidays.ForSubdivision("ES-MD").IsHoliday(time.Date(2026, 5, 2, 0, 0, 0, 0, time.UTC)) ||
		!holidays.ForSubdivision("ES-CT").IsHoliday(time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("unexpected Spanish autonomous community holiday checks")
	}

	// Canada: federal (CA) + all 13 provinces & territories (2026–2030, Calculated).
	ca := holidays.ForCountry(choros.CA)
	if !slices.Equal(ca.Coverage(), []int{2026, 2027, 2028, 2029, 2030}) {
		t.Fatalf("CA coverage: %v", ca.Coverage())
	}
	if len(ca.Holidays(2026)) != 10 {
		t.Fatalf("CA 2026: got %d holidays, want 10", len(ca.Holidays(2026)))
	}
	// Holidays Act Sunday rule: July 1, 2029 is Sunday -> observed Monday July 2, 2029.
	if ca.IsHoliday(time.Date(2029, 7, 1, 0, 0, 0, 0, time.UTC)) || !ca.IsHoliday(time.Date(2029, 7, 2, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("CA 2029 Canada Day should shift from Sunday July 1 to Monday July 2")
	}
	wantCACounts := map[subdivision.Code]int{
		"CA-AB": 9, "CA-BC": 11, "CA-MB": 9, "CA-NB": 8, "CA-NL": 6, "CA-NS": 6,
		"CA-NT": 11, "CA-NU": 11, "CA-ON": 9, "CA-PE": 8, "CA-QC": 9, "CA-SK": 10, "CA-YT": 11,
	}
	caSubs := subdivision.ByCountry(choros.CA)
	if len(caSubs) != 13 {
		t.Fatalf("expected 13 CA subdivisions, got %d", len(caSubs))
	}
	for _, s := range caSubs {
		cal := holidays.ForSubdivision(s.Code)
		if !slices.Equal(cal.Coverage(), []int{2026, 2027, 2028, 2029, 2030}) {
			t.Fatalf("%s coverage: %v", s.Code, cal.Coverage())
		}
		for _, year := range cal.Coverage() {
			list := cal.Holidays(year)
			if len(list) != wantCACounts[s.Code] {
				t.Fatalf("%s %d: got %d holidays, want %d", s.Code, year, len(list), wantCACounts[s.Code])
			}
			for _, h := range list {
				if h.Country != choros.CA || h.Subdivision != s.Code || h.Status != holidays.Calculated {
					t.Fatalf("%s %d: bad entry %+v", s.Code, year, h)
				}
				if s.Code == "CA-QC" && h.EnglishName() == h.Name {
					t.Fatalf("CA-QC missing English translation for %q", h.Name)
				}
			}
		}
		if cal.IsHoliday(time.Date(2029, 7, 1, 0, 0, 0, 0, time.UTC)) || !cal.IsHoliday(time.Date(2029, 7, 2, 0, 0, 0, 0, time.UTC)) {
			t.Fatalf("%s missing 2029-07-02 Canada Day Sunday shift", s.Code)
		}
	}
	if !holidays.ForSubdivision("CA-QC").IsHoliday(time.Date(2026, 6, 24, 0, 0, 0, 0, time.UTC)) ||
		holidays.ForSubdivision("CA-ON").IsHoliday(time.Date(2026, 6, 24, 0, 0, 0, 0, time.UTC)) ||
		holidays.ForSubdivision("CA-QC").IsHoliday(time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)) ||
		!holidays.ForSubdivision("CA-NU").IsHoliday(time.Date(2026, 7, 9, 0, 0, 0, 0, time.UTC)) ||
		!holidays.ForSubdivision("CA-YT").IsHoliday(time.Date(2026, 8, 17, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("unexpected Canadian provincial/territorial holiday checks")
	}
}

func TestAdditionalStatutoryCountries(t *testing.T) {
	wantYears := []int{2026, 2027, 2028, 2029, 2030}
	wantCounts := map[choros.Alpha2]int{
		choros.AT: 13,
		choros.BE: 10,
		choros.IT: 13,
		choros.MX: 7, // 8 in 2030
		choros.NL: 11,
		choros.NZ: 11,
	}
	for country, baseCount := range wantCounts {
		cal := holidays.ForCountry(country)
		if !slices.Equal(cal.Coverage(), wantYears) {
			t.Fatalf("%s coverage: %v", country, cal.Coverage())
		}
		for _, year := range wantYears {
			want := baseCount
			if country == choros.MX && year == 2030 {
				want = 8
			}
			list := cal.Holidays(year)
			if len(list) != want {
				t.Fatalf("%s %d: got %d holidays, want %d", country, year, len(list), want)
			}
			for _, h := range list {
				if h.Country != country || h.Subdivision != "" {
					t.Fatalf("%s %d: bad entry %+v", country, year, h)
				}
				if country != choros.NZ && h.EnglishName() == h.Name {
					t.Fatalf("%s %d: missing English translation for %q", country, year, h.Name)
				}
			}
		}
	}

	// Italy: Law 151/2025 reinstated Oct 4 (San Francesco d'Assisi) effective 2026.
	if !holidays.IsHoliday(choros.IT, time.Date(2027, 10, 4, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("IT missing reinstated Oct 4 San Francesco d'Assisi holiday")
	}
	// Mexico: Oct 1 presidential inauguration in 2030, not 2026.
	if holidays.IsHoliday(choros.MX, time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)) ||
		!holidays.IsHoliday(choros.MX, time.Date(2030, 10, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("MX Oct 1 sexennial inauguration rule mismatch")
	}
	// Netherlands: Bevrijdingsdag is Optional in 2026–2029 and National in 2030 (lustrum year).
	if holidays.IsHoliday(choros.NL, time.Date(2026, 5, 5, 0, 0, 0, 0, time.UTC)) ||
		!holidays.IsHoliday(choros.NL, time.Date(2030, 5, 5, 0, 0, 0, 0, time.UTC)) ||
		holidays.IsHoliday(choros.NL, time.Date(2026, 4, 3, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("NL Optional/National classification mismatch")
	}
	// New Zealand: Matariki 2026-07-10 Confirmed, Anzac Day 2026 Mondayised to Apr 27,
	// Christmas/Boxing Day 2027 Mondayised/Tuesdayised to Dec 27 & Dec 28.
	if !holidays.IsHoliday(choros.NZ, time.Date(2026, 7, 10, 0, 0, 0, 0, time.UTC)) ||
		!holidays.IsHoliday(choros.NZ, time.Date(2026, 4, 27, 0, 0, 0, 0, time.UTC)) ||
		!holidays.IsHoliday(choros.NZ, time.Date(2027, 12, 27, 0, 0, 0, 0, time.UTC)) ||
		!holidays.IsHoliday(choros.NZ, time.Date(2027, 12, 28, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("NZ Matariki / Mondayisation checks failed")
	}

	// Colombia: Ley 51 de 1983 (Emiliani Monday shifts) + Ley 2578 de 2026 (July 9 -> Mon July 13, 2026).
	if len(holidays.ByCountry(choros.CO, 2026)) != 19 ||
		!holidays.IsHoliday(choros.CO, time.Date(2026, 7, 13, 0, 0, 0, 0, time.UTC)) ||
		holidays.IsHoliday(choros.CO, time.Date(2026, 7, 9, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("CO Ley 2578 / Emiliani checks failed")
	}
	// In 2030, Sagrado Corazón (June 28) and San Pedro y San Pablo (June 29) both shift to Monday July 1.
	if got := holidays.ByCountry(choros.CO, 2030); len(got) != 18 {
		t.Fatalf("CO 2030 count = %d, want 18 (merged 2030-07-01)", len(got))
	}
	// Czech Republic: 13 statutory non-working days (Act No. 245/2000 Coll.), including Dec 24.
	if got := holidays.ByCountry(choros.CZ, 2026); len(got) != 13 ||
		!holidays.IsHoliday(choros.CZ, time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)) ||
		!holidays.IsHoliday(choros.CZ, time.Date(2026, 11, 17, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("CZ 2026 check failed: len=%d", len(got))
	}
	// Hungary: 12 statutory public holidays (Act I of 2012 § 102(1), Dec 24 added by Act LXXII of 2026).
	if got := holidays.ByCountry(choros.HU, 2026); len(got) != 12 ||
		!holidays.IsHoliday(choros.HU, time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)) ||
		!holidays.IsHoliday(choros.HU, time.Date(2026, 8, 20, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("HU 2026 check failed: len=%d", len(got))
	}
	// Romania: Orthodox Easter 2026-04-12 and 2027-05-02; Pentecost Monday coincides with June 1 in 2026.
	if got := holidays.ByCountry(choros.RO, 2026); len(got) != 16 ||
		!holidays.IsHoliday(choros.RO, time.Date(2026, 4, 12, 0, 0, 0, 0, time.UTC)) ||
		!holidays.IsHoliday(choros.RO, time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("RO 2026 check failed: len=%d", len(got))
	}
	if got := holidays.ByCountry(choros.RO, 2027); len(got) != 17 ||
		!holidays.IsHoliday(choros.RO, time.Date(2027, 5, 2, 0, 0, 0, 0, time.UTC)) ||
		!holidays.IsHoliday(choros.RO, time.Date(2027, 1, 6, 0, 0, 0, 0, time.UTC)) ||
		!holidays.IsHoliday(choros.RO, time.Date(2027, 1, 7, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("RO 2027 check failed: len=%d", len(got))
	}
	// South Africa: 2026-08-09 (Women's Day) is a Sunday -> Monday 2026-08-10 is also a public holiday.
	if !holidays.IsHoliday(choros.ZA, time.Date(2026, 8, 9, 0, 0, 0, 0, time.UTC)) ||
		!holidays.IsHoliday(choros.ZA, time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("ZA Sunday-to-Monday rule failed for 2026-08-09/10")
	}
	// Every generated holiday should have a translated or English label (no untranslated non-English fallback check needed).
	for _, cc := range []choros.Alpha2{
		choros.CO, choros.CZ, choros.HU, choros.RO, choros.ZA,
		choros.BG, choros.EE, choros.GR, choros.HR, choros.LT,
		choros.LU, choros.LV, choros.SI, choros.SK,
	} {
		for _, h := range holidays.ByCountry(cc, 2026) {
			if h.EnglishName() == "" {
				t.Errorf("%s %s: empty EnglishName", cc, h.Date.Format(time.DateOnly))
			}
		}
	}

	// Bulgaria: Art. 154(2) — 2027 May 1 (Sat) skips Orthodox Easter Sun/Mon (May 2–3) -> Tue May 4.
	if !holidays.IsHoliday(choros.BG, time.Date(2027, 5, 4, 0, 0, 0, 0, time.UTC)) ||
		!holidays.IsHoliday(choros.BG, time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("BG Art. 154(2) substitute rule failed")
	}
	// Estonia: 12 statutory days (Pühade ja tähtpäevade seadus).
	if got := holidays.ByCountry(choros.EE, 2026); len(got) != 12 {
		t.Fatalf("EE 2026 count = %d, want 12", len(got))
	}
	// Greece: 9 mandatory statutory holidays (Law 4808/2021 Art. 60), Orthodox Easter Monday 2026-04-13.
	if got := holidays.ByCountry(choros.GR, 2026); len(got) != 9 ||
		!holidays.IsHoliday(choros.GR, time.Date(2026, 4, 13, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("GR 2026 check failed: len=%d", len(got))
	}
	// Croatia: 14 statutory days (NN 110/2019), including Nov 18 Remembrance Day.
	if got := holidays.ByCountry(choros.HR, 2026); len(got) != 14 ||
		!holidays.IsHoliday(choros.HR, time.Date(2026, 11, 18, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("HR 2026 check failed: len=%d", len(got))
	}
	// Lithuania: 16 statutory days (Labour Code Art. 123), including Nov 2 All Souls' Day.
	if got := holidays.ByCountry(choros.LT, 2026); len(got) != 16 ||
		!holidays.IsHoliday(choros.LT, time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("LT 2026 check failed: len=%d", len(got))
	}
	// Luxembourg: 11 statutory days (Art. L.232-2), including May 9 Europe Day.
	if got := holidays.ByCountry(choros.LU, 2026); len(got) != 11 ||
		!holidays.IsHoliday(choros.LU, time.Date(2026, 5, 9, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("LU 2026 check failed: len=%d", len(got))
	}
	// Latvia: 2027-05-04 is Tuesday (no shift); 2028-11-18 is Saturday -> Monday 2028-11-20 observed.
	if !holidays.IsHoliday(choros.LV, time.Date(2028, 11, 20, 0, 0, 0, 0, time.UTC)) ||
		holidays.IsHoliday(choros.LV, time.Date(2026, 5, 5, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("LV May 4 / Nov 18 Monday shift check failed")
	}
	// Slovenia: 15 work-free statutory days (ZPDPD), including Jan 2 and May 2.
	if got := holidays.ByCountry(choros.SI, 2026); len(got) != 15 ||
		!holidays.IsHoliday(choros.SI, time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)) ||
		!holidays.IsHoliday(choros.SI, time.Date(2026, 5, 2, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("SI 2026 check failed: len=%d", len(got))
	}
	// Slovakia: 11 non-working days in 2026 (May 8 & Sep 15 temporary working days); 13 in 2027.
	if got := holidays.ByCountry(choros.SK, 2026); len(got) != 11 ||
		holidays.IsHoliday(choros.SK, time.Date(2026, 5, 8, 0, 0, 0, 0, time.UTC)) ||
		holidays.IsHoliday(choros.SK, time.Date(2026, 9, 15, 0, 0, 0, 0, time.UTC)) ||
		holidays.IsHoliday(choros.SK, time.Date(2026, 11, 17, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("SK 2026 consolidation check failed: len=%d", len(got))
	}
	if got := holidays.ByCountry(choros.SK, 2027); len(got) != 13 ||
		!holidays.IsHoliday(choros.SK, time.Date(2027, 5, 8, 0, 0, 0, 0, time.UTC)) ||
		!holidays.IsHoliday(choros.SK, time.Date(2027, 9, 15, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("SK 2027 check failed: len=%d", len(got))
	}
}

func TestSingaporeHolidays(t *testing.T) {
	cal := holidays.ForCountry(choros.SG)
	if !slices.Equal(cal.Coverage(), []int{2026, 2027}) || len(cal.Sources()) != 2 {
		t.Fatalf("coverage %v, sources %v", cal.Coverage(), cal.Sources())
	}
	observed := map[string]string{"2026-06-01": "Vesak Day", "2026-08-10": "National Day", "2026-11-09": "Deepavali", "2027-02-08": "Chinese New Year"}
	for year, count := range map[int]int{2026: 14, 2027: 12} {
		list := cal.Holidays(year)
		if len(list) != count {
			t.Fatalf("%d: got %d holidays", year, len(list))
		}
		for i, h := range list {
			name, want := observed[h.Date.Format(time.DateOnly)]
			if h.Type != holidays.National || h.Observed != want {
				t.Fatalf("unexpected holiday %+v", h)
			}
			if want {
				if i == 0 || h.Name != name || list[i-1].Name != name || !list[i-1].Date.AddDate(0, 0, 1).Equal(h.Date) {
					t.Fatalf("missing original holiday for %+v", h)
				}
				delete(observed, h.Date.Format(time.DateOnly))
			}
		}
	}
	if len(observed) != 0 {
		t.Fatalf("missing observed days: %v", observed)
	}
}

func TestBrazil2027CalculatedNational(t *testing.T) {
	want := map[string]string{
		"2027-01-01": "Confraternização Universal",
		"2027-03-26": "Paixão de Cristo",
		"2027-04-21": "Tiradentes",
		"2027-05-01": "Dia Mundial do Trabalho",
		"2027-09-07": "Independência do Brasil",
		"2027-10-12": "Nossa Senhora Aparecida",
		"2027-11-02": "Finados",
		"2027-11-15": "Proclamação da República",
		"2027-11-20": "Dia Nacional de Zumbi e da Consciência Negra",
		"2027-12-25": "Natal",
	}
	list := holidays.ByCountry(choros.BR, 2027)
	if len(list) != len(want) {
		t.Fatalf("BR 2027: got %d entries, want %d: %+v", len(list), len(want), list)
	}
	for _, h := range list {
		name, ok := want[h.Date.Format(time.DateOnly)]
		if !ok || h.Name != name || h.Type != holidays.National || h.Status != holidays.Calculated || h.Observed {
			t.Fatalf("unexpected BR 2027 entry %+v", h)
		}
	}
	if !holidays.HasCoverage(choros.BR, 2027) || holidays.HasCoverage(choros.BR, 2028) || holidays.ByCountry(choros.BR, 2028) != nil {
		t.Fatal("BR coverage should end at 2027")
	}
	for _, s := range subdivision.ByCountry(choros.BR) {
		if !holidays.ForSubdivision(s.Code).HasCoverage(2027) {
			t.Fatalf("%s missing 2027 coverage", s.Code)
		}
	}
	for _, tc := range []struct {
		region subdivision.Code
		date   string
		want   bool
	}{
		{"BR-ES", "2027-04-05", true},
		{"BR-RJ", "2027-02-09", true},
		{"BR-RJ", "2027-05-27", true},
		{"BR-SP", "2027-02-09", false},
		{"BR-SP", "2027-05-27", false},
		{"BR-SC", "2027-08-15", true},
		{"BR-SC", "2027-11-28", true},
		{"BR-CE", "2027-03-25", true},
	} {
		d, err := time.Parse(time.DateOnly, tc.date)
		if err != nil {
			t.Fatal(err)
		}
		if got := holidays.ForSubdivision(tc.region).IsHoliday(d); got != tc.want {
			t.Fatalf("%s %s: IsHoliday = %v, want %v", tc.region, tc.date, got, tc.want)
		}
	}
	next, err := holidays.AddBusinessDays(choros.BR, time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC), 1)
	if err != nil || next.Format(time.DateOnly) != "2027-01-04" {
		t.Fatalf("AddBusinessDays across 2027-01-01: %v %v", next, err)
	}
}
