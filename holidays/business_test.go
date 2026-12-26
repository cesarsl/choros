package holidays_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/holidays"
	"github.com/tabularium-orbis/choros/subdivision"
)

func TestCoverageBoundaries(t *testing.T) {
	last := time.Date(2027, 12, 31, 14, 0, 0, 0, time.UTC)
	if !holidays.HasCoverage(choros.BR, 2027) || holidays.HasCoverage(choros.BR, 2028) || holidays.HasCoverage("XX", 2027) {
		t.Fatal("coverage")
	}
	if ok, err := holidays.IsBusinessDay(choros.BR, last); err != nil || !ok {
		t.Fatal("last covered day", err)
	}
	if n, err := holidays.BusinessDaysBetween(choros.BR, last, last.AddDate(0, 0, 1)); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	years := holidays.Coverage(choros.BR)
	last = last.AddDate(years[len(years)-1]-2027, 0, 0)
	nextYear := last.AddDate(0, 0, 1)
	forward, err := holidays.BusinessDaysBetween(choros.BR, last, nextYear)
	if err != nil {
		t.Fatal(err)
	}
	reverse, err := holidays.ForCountry(choros.BR).BusinessDaysBetween(nextYear, last)
	if err != nil || reverse != -forward {
		t.Fatalf("reverse boundary: %d %v, forward=%d", reverse, err, forward)
	}
	for _, n := range []int{1, math.MaxInt} {
		if got, err := holidays.AddBusinessDays(choros.BR, last, n); !errors.Is(err, holidays.ErrNoCoverage) || !got.IsZero() {
			t.Fatal(got, err)
		}
	}
	if _, err := holidays.AddBusinessDays(choros.BR, last, math.MinInt); !errors.Is(err, holidays.ErrNoCoverage) {
		t.Fatal(err)
	}
	if _, err := holidays.BusinessDaysBetween(choros.BR, last, last.AddDate(0, 0, 2)); !errors.Is(err, holidays.ErrNoCoverage) {
		t.Fatal(err)
	}
	if _, err := holidays.BusinessDaysBetween("XX", last, last); !errors.Is(err, holidays.ErrNoCoverage) {
		t.Fatalf("expected ErrNoCoverage for BusinessDaysBetween(XX, t, t), got %v", err)
	}
	uncovered := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := holidays.BusinessDaysBetween(choros.BR, uncovered, uncovered); !errors.Is(err, holidays.ErrNoCoverage) {
		t.Fatalf("expected ErrNoCoverage for uncovered same-day interval, got %v", err)
	}
	if _, err := holidays.IsBusinessDay("XX", last); !errors.Is(err, holidays.ErrNoCoverage) {
		t.Fatal(err)
	}
	var zero holidays.Calendar
	if _, err := zero.IsBusinessDay(last); !errors.Is(err, holidays.ErrNoCoverage) || err.Error() != "holidays: no calendar coverage in "+last.Format("2006") {
		t.Fatalf("zero Calendar error = %v", err)
	}
	if len(holidays.SupportedCountries()) != 46 {
		t.Fatalf("SupportedCountries() = %d, want 46", len(holidays.SupportedCountries()))
	}
	if len(holidays.SupportedSubdivisions()) != 113 {
		t.Fatalf("SupportedSubdivisions() = %d, want 113", len(holidays.SupportedSubdivisions()))
	}
}

func TestHolidayArithmetic(t *testing.T) {
	loc := time.FixedZone("BRT", -3*3600)
	start := time.Date(2026, 12, 24, 23, 15, 0, 0, loc)
	end := start.AddDate(0, 0, 4)
	for _, n := range []int{-1, 0, 1} {
		a, b := start, end
		if n < 0 {
			a, b = b, a
		}
		if n == 0 {
			b = a
		}
		if got, err := holidays.AddBusinessDays(choros.BR, a, n); err != nil || got != b {
			t.Fatal(got, err)
		}
		if got, err := holidays.BusinessDaysBetween(choros.BR, a, b); err != nil || got != n {
			t.Fatal(got, err)
		}
	}
	us := time.Date(2027, 12, 30, 9, 0, 0, 0, time.UTC)
	if got, err := holidays.AddBusinessDays(choros.US, us, 1); err != nil || got.Format(time.DateOnly) != "2028-01-03" {
		t.Fatal(got, err)
	}
	if got, err := holidays.NextBusinessDay(choros.US, us); err != nil || got.Format(time.DateOnly) != "2028-01-03" {
		t.Fatal(got, err)
	}
	for _, country := range []choros.Alpha2{
		choros.AT, choros.BE, choros.BR, choros.CA, choros.CL, choros.DE, choros.DK,
		choros.ES, choros.FI, choros.FR, choros.GB, choros.IE, choros.IT, choros.JP,
		choros.MX, choros.NL, choros.NO, choros.NZ, choros.PL, choros.PT, choros.SE, choros.US,
	} {
		a := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		b := a.AddDate(1, 0, 0)
		count := 0
		for d := a; d.Before(b); d = d.AddDate(0, 0, 1) {
			ok, err := holidays.IsBusinessDay(country, d)
			if err != nil {
				t.Fatal(err)
			}
			if ok {
				count++
			}
		}
		if got, err := holidays.BusinessDaysBetween(country, a, b); err != nil || got != count {
			t.Fatal(country, got, count, err)
		}
	}
}

func TestSubdivisionBusinessDayArithmetic(t *testing.T) {
	var cals []holidays.Calendar
	for _, code := range []subdivision.Code{"GB-ENG", "GB-WLS", "GB-SCT", "GB-NIR"} {
		cals = append(cals, holidays.ForSubdivision(code))
	}
	for _, s := range subdivision.ByCountry(choros.DE) {
		cals = append(cals, holidays.ForSubdivision(s.Code))
	}
	for _, s := range subdivision.ByCountry(choros.BR) {
		cals = append(cals, holidays.ForSubdivision(s.Code))
	}
	for _, s := range subdivision.ByCountry(choros.CA) {
		cals = append(cals, holidays.ForSubdivision(s.Code))
	}
	for _, code := range []subdivision.Code{
		"ES-AN", "ES-AR", "ES-AS", "ES-CB", "ES-CE", "ES-CL", "ES-CM", "ES-CN", "ES-CT",
		"ES-EX", "ES-GA", "ES-IB", "ES-MC", "ES-MD", "ES-ML", "ES-NC", "ES-PV", "ES-RI", "ES-VC",
	} {
		cals = append(cals, holidays.ForSubdivision(code))
	}

	a := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	b := a.AddDate(1, 0, 0)
	for _, cal := range cals {
		count := 0
		for d := a; d.Before(b); d = d.AddDate(0, 0, 1) {
			ok, err := cal.IsBusinessDay(d)
			if err != nil {
				t.Fatalf("%s: %v", cal.Subdivision(), err)
			}
			if ok {
				count++
			}
		}
		got, err := cal.BusinessDaysBetween(a, b)
		if err != nil || got != count {
			t.Fatalf("%s: BusinessDaysBetween=%d, want %d (err=%v)", cal.Subdivision(), got, count, err)
		}
		rev, err := cal.BusinessDaysBetween(b, a)
		if err != nil || rev != -count {
			t.Fatalf("%s: reverse BusinessDaysBetween=%d, want %d", cal.Subdivision(), rev, -count)
		}
	}

	// Regional divergence checks:
	// 1. July 9, 2026 (Thu) is a holiday in BR-SP, but a business day in BR-RJ.
	wedJul8 := time.Date(2026, 7, 8, 10, 0, 0, 0, time.UTC)
	spNext, err := holidays.ForSubdivision("BR-SP").AddBusinessDays(wedJul8, 1)
	if err != nil || spNext.Format(time.DateOnly) != "2026-07-10" {
		t.Fatalf("BR-SP next business day = %v, %v", spNext, err)
	}
	rjNext, err := holidays.ForSubdivision("BR-RJ").AddBusinessDays(wedJul8, 1)
	if err != nil || rjNext.Format(time.DateOnly) != "2026-07-09" {
		t.Fatalf("BR-RJ next business day = %v, %v", rjNext, err)
	}

	// 2. Jan 6, 2026 (Tue, Epiphany) is a holiday in DE-BY, but a business day in DE-BE.
	monJan5 := time.Date(2026, 1, 5, 9, 0, 0, 0, time.UTC)
	byNext, err := holidays.ForSubdivision("DE-BY").AddBusinessDays(monJan5, 1)
	if err != nil || byNext.Format(time.DateOnly) != "2026-01-07" {
		t.Fatalf("DE-BY next business day = %v, %v", byNext, err)
	}
	beNext, err := holidays.ForSubdivision("DE-BE").AddBusinessDays(monJan5, 1)
	if err != nil || beNext.Format(time.DateOnly) != "2026-01-06" {
		t.Fatalf("DE-BE next business day = %v, %v", beNext, err)
	}

	// 3. Japan Silver Week 2026: skips Mon Sep 21, Tue Sep 22 (Citizen's Holiday), Wed Sep 23.
	friSep18 := time.Date(2026, 9, 18, 9, 0, 0, 0, time.UTC)
	jpNext, err := holidays.ForCountry(choros.JP).AddBusinessDays(friSep18, 1)
	if err != nil || jpNext.Format(time.DateOnly) != "2026-09-24" {
		t.Fatalf("JP Silver Week next business day = %v, %v", jpNext, err)
	}

	// 4. Spain Maundy Thursday 2026-04-02: holiday in ES-MD, business day in ES-CT.
	wedApr1 := time.Date(2026, 4, 1, 9, 0, 0, 0, time.UTC)
	mdNext, err := holidays.ForSubdivision("ES-MD").AddBusinessDays(wedApr1, 1)
	if err != nil || mdNext.Format(time.DateOnly) != "2026-04-06" {
		t.Fatalf("ES-MD next business day = %v, %v", mdNext, err)
	}
	ctNext, err := holidays.ForSubdivision("ES-CT").AddBusinessDays(wedApr1, 1)
	if err != nil || ctNext.Format(time.DateOnly) != "2026-04-02" {
		t.Fatalf("ES-CT next business day = %v, %v", ctNext, err)
	}

	// 5. Canada 2026-06-24 (Saint-Jean-Baptiste): holiday in CA-QC, business day in CA-ON.
	tueJun23 := time.Date(2026, 6, 23, 9, 0, 0, 0, time.UTC)
	qcNext, err := holidays.ForSubdivision("CA-QC").AddBusinessDays(tueJun23, 1)
	if err != nil || qcNext.Format(time.DateOnly) != "2026-06-25" {
		t.Fatalf("CA-QC next business day = %v, %v", qcNext, err)
	}
	onNext, err := holidays.ForSubdivision("CA-ON").AddBusinessDays(tueJun23, 1)
	if err != nil || onNext.Format(time.DateOnly) != "2026-06-24" {
		t.Fatalf("CA-ON next business day = %v, %v", onNext, err)
	}

	// Unsupported subdivision returns ErrNoCoverage.
	if _, err := holidays.ForSubdivision("US-CA").IsBusinessDay(a); !errors.Is(err, holidays.ErrNoCoverage) {
		t.Fatalf("expected ErrNoCoverage for US-CA, got %v", err)
	}
	if _, err := holidays.ForSubdivision("BR-ZZ").AddBusinessDays(a, 1); !errors.Is(err, holidays.ErrNoCoverage) {
		t.Fatalf("expected ErrNoCoverage for BR-ZZ, got %v", err)
	}
}

func TestNewStatutoryCountries(t *testing.T) {
	// Chile: solstice shifts to June 20 in 2028/2029, Sept 17 extra day in 2027,
	// Oct 31 shifts to Fri Oct 27 (2028) and Fri Nov 2 (2029), June 29 shifts Mon.
	for _, date := range []string{"2026-06-21", "2027-09-17", "2028-06-20", "2028-10-27", "2029-06-20", "2029-11-02"} {
		d, _ := time.Parse(time.DateOnly, date)
		if !holidays.IsHoliday(choros.CL, d) {
			t.Errorf("expected CL holiday on %s", date)
		}
	}
	if !holidays.IsHoliday(choros.PL, time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)) {
		t.Error("expected PL Wigilia (2026-12-24)")
	}
	if len(holidays.ByCountry(choros.PL, 2026)) != 14 {
		t.Errorf("PL 2026 count = %d, want 14", len(holidays.ByCountry(choros.PL, 2026)))
	}
	if len(holidays.ByCountry(choros.DK, 2026)) != 10 {
		t.Errorf("DK 2026 count = %d, want 10 (Store bededag abolished)", len(holidays.ByCountry(choros.DK, 2026)))
	}
	if len(holidays.ByCountry(choros.FI, 2026)) != 13 || len(holidays.ByCountry(choros.SE, 2026)) != 13 {
		t.Error("expected 13 holidays for FI and SE in 2026")
	}
	// Ireland S.I. No. 50/2022: St. Brigid's Day is Friday Feb 1 in 2030.
	if !holidays.IsHoliday(choros.IE, time.Date(2030, 2, 1, 0, 0, 0, 0, time.UTC)) {
		t.Error("expected IE St. Brigid's Day on 2030-02-01")
	}
	// Norway 2027: May 17 (Grunnlovsdagen) coincides with Andre pinsedag.
	if no2027 := holidays.ByCountry(choros.NO, 2027); len(no2027) != 11 {
		t.Errorf("NO 2027 count = %d, want 11 (May 17 coincides with Andre pinsedag)", len(no2027))
	}
}

func BenchmarkCalendarIsHoliday(b *testing.B) {
	cal := holidays.ForSubdivision("DE-BY")
	d := time.Date(2026, 1, 6, 12, 0, 0, 0, time.UTC)
	b.ReportAllocs()
	for b.Loop() {
		if !cal.IsHoliday(d) {
			b.Fatal("expected Epiphany")
		}
	}
}

func BenchmarkCalendarAddBusinessDays(b *testing.B) {
	cal := holidays.ForSubdivision("BR-SP")
	start := time.Date(2026, 7, 8, 9, 0, 0, 0, time.UTC)
	b.ReportAllocs()
	for b.Loop() {
		if _, err := cal.AddBusinessDays(start, 10); err != nil {
			b.Fatal(err)
		}
	}
}

func FuzzForSubdivision(f *testing.F) {
	for _, seed := range []string{"BR-SP", "de-by", "ES-CT", "CA-QC", "GB-SCT", "US-CA", "", "??"} {
		f.Add(seed)
	}
	d := time.Date(2026, 7, 9, 0, 0, 0, 0, time.UTC)
	f.Fuzz(func(t *testing.T, code string) {
		cal := holidays.ForSubdivision(subdivision.Code(code))
		_ = cal.String()
		_ = cal.Coverage()
		_ = cal.IsHoliday(d)
		_, _ = cal.IsBusinessDay(d)
	})
}

func TestSingaporeBusinessDays(t *testing.T) {
	cal := holidays.ForCountry(choros.SG)
	for _, tc := range []struct{ start, next string }{
		{"2026-05-29", "2026-06-02"}, // Vesak Day observed on Monday
		{"2026-12-31", "2027-01-04"},
		{"2027-02-05", "2027-02-09"}, // both days of Chinese New Year and the observed Monday
		{"2027-04-30", "2027-05-03"}, // Saturday Labour Day
	} {
		start, err := time.Parse(time.DateOnly, tc.start)
		if err != nil {
			t.Fatal(err)
		}
		next, err := cal.AddBusinessDays(start, 1)
		if err != nil || next.Format(time.DateOnly) != tc.next {
			t.Fatalf("%s + 1 = %v, %v", tc.start, next, err)
		}
		if n, err := cal.BusinessDaysBetween(start, next); err != nil || n != 1 {
			t.Fatalf("[%s, %s) = %d, %v", tc.start, tc.next, n, err)
		}
	}
	if _, err := cal.NextBusinessDay(time.Date(2027, 12, 31, 0, 0, 0, 0, time.UTC)); !errors.Is(err, holidays.ErrNoCoverage) {
		t.Fatalf("crossing into 2028: %v", err)
	}
}
