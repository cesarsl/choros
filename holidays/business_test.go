package holidays_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/holidays"
)

func TestCoverageBoundaries(t *testing.T) {
	last := time.Date(2026, 12, 31, 14, 0, 0, 0, time.UTC)
	if !holidays.HasCoverage(choros.BR, 2026) || holidays.HasCoverage("XX", 2026) {
		t.Fatal("coverage")
	}
	if ok, err := holidays.IsBusinessDay(choros.BR, last); err != nil || !ok {
		t.Fatal("optional day", err)
	}
	if n, err := holidays.BusinessDaysBetween(choros.BR, last, last.AddDate(0, 0, 1)); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	years := holidays.Coverage(choros.BR)
	last = last.AddDate(years[len(years)-1]-2026, 0, 0)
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
	if _, err := holidays.IsBusinessDay("XX", last); !errors.Is(err, holidays.ErrNoCoverage) {
		t.Fatal(err)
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
	for _, country := range []choros.Alpha2{choros.GB, choros.US, choros.FR, choros.BR, choros.PT, choros.DE} {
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
